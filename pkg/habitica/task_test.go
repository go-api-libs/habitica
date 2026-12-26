package habitica_test

import (
	"net/http"
	"net/url"
	"testing"
	"uuid"

	"github.com/go-api-libs/api/apitest"
	"github.com/go-api-libs/habitica/pkg/habitica"
)

// A task holds a checklist, and a monthly daily the weeks it is due in, though every task recorded has neither.
func TestGetTaskByID_ChecklistAndWeeks(t *testing.T) {
	t.Parallel()

	const id = "2b774d70-ec8b-41c1-8967-eb6b13d962ba"

	base := apitest.BodyServer(t, http.StatusOK, "application/json", []byte(`{"success":true,"data":{
		"_id":"`+id+`","id":"`+id+`","type":"daily","text":"Clean","weeksOfMonth":[0,2],
		"checklist":[{"completed":true,"text":"Kitchen","id":"5f12bfba-da30-4733-ad01-9c42f9817975"}]}}`))

	c, err := habitica.NewClient(habitica.WithBaseURL(&url.URL{Scheme: base.Scheme, Host: base.Host}),
		habitica.WithAPIKey("key"), habitica.WithAPIUser("user"))
	if err != nil {
		t.Fatal(err)
	}

	rsp, err := c.GetTaskByID(t.Context(), uuid.MustParse(id))
	if err != nil {
		t.Fatal(err)
	}

	task := rsp.Data
	if len(task.WeeksOfMonth) != 2 || len(task.Checklist) != 1 {
		t.Errorf("got weeks %v and checklist %v", task.WeeksOfMonth, task.Checklist)
	}
}
