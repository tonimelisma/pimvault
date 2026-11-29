package backup_test

import (
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/tonimelisma/pimvault/internal/archive"
	"github.com/tonimelisma/pimvault/internal/backup"
	"github.com/tonimelisma/pimvault/internal/gcal"
	"github.com/tonimelisma/pimvault/internal/gcal/gcaltest"
	"github.com/tonimelisma/pimvault/internal/gmail"
	"github.com/tonimelisma/pimvault/internal/gmail/gmailtest"
	"github.com/tonimelisma/pimvault/internal/gpeople"
	"github.com/tonimelisma/pimvault/internal/gpeople/gpeopletest"
	"github.com/tonimelisma/pimvault/internal/graph"
	"github.com/tonimelisma/pimvault/internal/graph/graphtest"
	"github.com/tonimelisma/pimvault/internal/gtasks"
	"github.com/tonimelisma/pimvault/internal/gtasks/gtaskstest"
)

// requestLog is an HTTP client that records every request URL it sends.
type requestLog struct {
	mu   sync.Mutex
	urls []*url.URL
}

func (l *requestLog) RoundTrip(req *http.Request) (*http.Response, error) {
	l.mu.Lock()
	l.urls = append(l.urls, req.URL)
	l.mu.Unlock()

	resp, err := http.DefaultTransport.RoundTrip(req)
	if err != nil {
		return nil, fmt.Errorf("send %s: %w", req.URL.Path, err)
	}

	return resp, nil
}

func (l *requestLog) client() *http.Client { return &http.Client{Transport: l} }

// dateFilters returns every request parameter that limits a listing by date:
// a date parameter, a Gmail search with a date term, or a Graph $filter or
// $search on a date property.
func (l *requestLog) dateFilters() []string {
	// The query parameters the providers' list endpoints narrow a listing by
	// date with.
	dateParams := []string{
		"timeMin", "timeMax", "updatedMin", // Google Calendar
		"completedMin", "completedMax", "dueMin", "dueMax", // Google Tasks
		"startDateTime", "endDateTime", // Graph calendarView
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	var found []string

	for _, u := range l.urls {
		for name, values := range u.Query() {
			for _, v := range values {
				lower := strings.ToLower(v)

				switch {
				case slices.Contains(dateParams, name),
					name == "q" && containsAny(lower, "after:", "before:", "older_than:", "newer_than:"),
					(name == "$filter" || name == "$search") && strings.Contains(lower, "datetime"):
					found = append(found, u.Path+"?"+name+"="+v)
				}
			}
		}
	}

	return found
}

func containsAny(s string, subs ...string) bool {
	return slices.ContainsFunc(subs, func(sub string) bool { return strings.Contains(s, sub) })
}

const (
	oldMail = "Date: Thu, 01 Apr 2004 09:00:00 +0000\r\nSubject: old\r\n\r\nold\r\n"
	newMail = "Date: Tue, 01 Sep 2026 09:00:00 +0000\r\nSubject: new\r\n\r\nnew\r\n"
)

// historyStore is an empty archive store and its root.
func historyStore(t *testing.T, ext string) (archive.Store, string) {
	t.Helper()

	root := filepath.Join(t.TempDir(), "archive")

	return archive.NewStore(root, ext).KeepingAside(root + "-aside"), root
}

// A first backup of each data type of each provider keeps items from decades
// ago next to new ones, and no listing it sends is limited by date.
//
// Validates: PV-005
func TestBackup_WholeHistoryWithNoCutoff(t *testing.T) {
	for name, run := range map[string]func(*testing.T){
		"gmail mail":       wholeHistoryGmail,
		"google calendar":  wholeHistoryGoogleCalendar,
		"google contacts":  wholeHistoryGoogleContacts,
		"google tasks":     wholeHistoryGoogleTasks,
		"outlook mail":     wholeHistoryOutlookMail,
		"outlook calendar": wholeHistoryOutlookCalendar,
		"outlook contacts": wholeHistoryOutlookContacts,
		"outlook tasks":    wholeHistoryOutlookTasks,
	} {
		t.Run(name, run)
	}
}

func wholeHistoryGmail(t *testing.T) {
	t.Helper()

	srv, log := gmailtest.New(t), &requestLog{}
	srv.Add("m-old", oldMail, "INBOX")
	srv.Add("m-new", newMail, "INBOX")
	st, root := historyStore(t, ".eml")

	run := &backup.GmailMail{Client: gmail.New(log.client(), srv.URL), Store: st, Logger: slog.New(slog.DiscardHandler)}
	_, _, err := run.Run(t.Context(), nil)
	require.NoError(t, err)

	assert.Equal(t, []string{"Inbox/m-new.eml", "Inbox/m-old.eml"}, listFiles(t, root))
	assert.Empty(t, log.dateFilters())
}

func wholeHistoryGoogleCalendar(t *testing.T) {
	t.Helper()

	srv, log := gcaltest.New(t), &requestLog{}
	srv.AddCalendar(gcal.Calendar{ID: "user@gmail.example.com", Summary: "user@gmail.example.com", Primary: true, TimeZone: "UTC"}, "owner")
	srv.Put("user@gmail.example.com", timed("e-old", "Old", "2006-04-01"))
	srv.Put("user@gmail.example.com", timed("e-new", "New", "2026-09-01"))
	st, root := historyStore(t, ".ics")

	run := &backup.GoogleCalendars{Client: gcal.New(log.client(), srv.URL), Store: st, Logger: slog.New(slog.DiscardHandler), Owner: "user@gmail.example.com"}
	_, _, err := run.Run(t.Context(), nil)
	require.NoError(t, err)

	assert.Equal(t, []string{"Calendar/e-new.ics", "Calendar/e-old.ics"}, listFiles(t, root))
	assert.Empty(t, log.dateFilters())
}

func wholeHistoryGoogleContacts(t *testing.T) {
	t.Helper()

	srv, log := gpeopletest.New(t), &requestLog{}
	srv.Put(contact(t, "c-old", "Old", `"birthdays": [{"date": {"year": 1931, "month": 5, "day": 2}}]`))
	srv.Put(contact(t, "c-new", "New"))
	st, root := historyStore(t, ".vcf")

	run := &backup.GoogleContacts{Client: gpeople.New(log.client(), log.client(), srv.URL), Store: st, Logger: slog.New(slog.DiscardHandler)}
	_, _, err := run.Run(t.Context(), nil)
	require.NoError(t, err)

	assert.Equal(t, []string{"Contacts/c-new.vcf", "Contacts/c-old.vcf"}, listFiles(t, root))
	assert.Empty(t, log.dateFilters())
}

func wholeHistoryGoogleTasks(t *testing.T) {
	t.Helper()

	srv, log := gtaskstest.New(t), &requestLog{}
	srv.AddList(gtasks.List{ID: "l-default", Title: "My Tasks"})
	srv.Put("l-default", gtasks.Task{
		ID: "t-old", Title: "Old", Status: "completed",
		Due: "2009-03-01T00:00:00.000Z", Completed: "2009-03-02T08:00:00.000Z", Updated: "2009-03-02T08:00:00.000Z",
	}, true)
	srv.Put("l-default", gtasks.Task{ID: "t-new", Title: "New", Status: "needsAction", Updated: "2026-09-01T10:00:00.000Z"}, false)
	st, root := historyStore(t, ".ics")

	run := &backup.GoogleTasks{Client: gtasks.New(log.client(), srv.URL), Store: st, Logger: slog.New(slog.DiscardHandler)}
	_, _, err := run.Run(t.Context(), nil)
	require.NoError(t, err)

	assert.Equal(t, []string{"Tasks/t-new.ics", "Tasks/t-old.ics"}, listFiles(t, root))
	assert.Empty(t, log.dateFilters())
}

func wholeHistoryOutlookMail(t *testing.T) {
	t.Helper()

	srv, log := graphtest.New(t), &requestLog{}
	srv.Add("m-old", "f-inbox", oldMail)
	srv.Add("m-new", "f-inbox", newMail)
	st, root := historyStore(t, ".eml")

	run := &backup.OutlookMail{Client: graph.New(log.client(), srv.URL), Store: st, Logger: slog.New(slog.DiscardHandler)}
	_, _, err := run.Run(t.Context(), nil)
	require.NoError(t, err)

	assert.Equal(t, []string{"Inbox/m-new.eml", "Inbox/m-old.eml"}, listFiles(t, root))
	assert.Empty(t, log.dateFilters())
}

func wholeHistoryOutlookCalendar(t *testing.T) {
	t.Helper()

	srv, log := graphtest.New(t), &requestLog{}
	srv.AddCalendar(outlookCalendar("cal-default", "Calendar", true))

	old := outlookEvent("e-old", "Old")
	old.Start.DateTime, old.End.DateTime = "2008-05-01T08:00:00.0000000", "2008-05-01T09:00:00.0000000"
	old.LastModifiedDateTime = "2008-04-01T00:00:00Z"
	srv.SetEvents("cal-default", old, outlookEvent("e-new", "New"))
	st, root := historyStore(t, ".ics")

	run := &backup.OutlookCalendars{Client: graph.New(log.client(), srv.URL), Store: st, Logger: slog.New(slog.DiscardHandler), Owner: "outlook_abc@outlook.example.com"}
	_, _, err := run.Run(t.Context(), nil)
	require.NoError(t, err)

	assert.Equal(t, []string{"Calendar/e-new.ics", "Calendar/e-old.ics"}, listFiles(t, root))
	assert.Empty(t, log.dateFilters())
}

func wholeHistoryOutlookContacts(t *testing.T) {
	t.Helper()

	srv, log := graphtest.New(t), &requestLog{}
	old := outlookContact("c-old", "Old")
	old.LastModifiedDateTime = "2010-06-01T00:00:00Z"
	srv.PutContact(graph.DefaultContactFolder, old)
	srv.PutContact(graph.DefaultContactFolder, outlookContact("c-new", "New"))
	st, root := historyStore(t, ".vcf")

	run := &backup.OutlookContacts{Client: graph.New(log.client(), srv.URL), Store: st, Logger: slog.New(slog.DiscardHandler)}
	_, _, err := run.Run(t.Context(), nil)
	require.NoError(t, err)

	assert.Equal(t, []string{"Contacts/c-new.vcf", "Contacts/c-old.vcf"}, listFiles(t, root))
	assert.Empty(t, log.dateFilters())
}

func wholeHistoryOutlookTasks(t *testing.T) {
	t.Helper()

	srv, log := graphtest.New(t), &requestLog{}
	srv.AddTaskList(graph.TaskList{ID: "l-default", DisplayName: "Tasks", WellknownListName: graph.DefaultTaskList, IsOwner: true})

	old := todoTask("t-old", "Old")
	old.Status = "completed"
	old.CreatedDateTime, old.LastModifiedDateTime = "2011-01-01T10:00:00Z", "2011-01-02T10:00:00Z"
	old.CompletedDateTime = &graph.DateTimeZone{DateTime: "2011-01-02T00:00:00.0000000", TimeZone: "UTC"}
	srv.PutTask("l-default", old)
	srv.PutTask("l-default", todoTask("t-new", "New"))
	st, root := historyStore(t, ".ics")

	run := &backup.OutlookTasks{Client: graph.New(log.client(), srv.URL), Store: st, Logger: slog.New(slog.DiscardHandler)}
	_, _, err := run.Run(t.Context(), nil)
	require.NoError(t, err)

	assert.Equal(t, []string{"Tasks/t-new.ics", "Tasks/t-old.ics"}, listFiles(t, root))
	assert.Empty(t, log.dateFilters())
}
