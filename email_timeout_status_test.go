package reghelp

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"
)

func TestTaskStatus_IsTerminal(t *testing.T) {
	terminal := map[TaskStatus]bool{
		TaskStatusWait:       false,
		TaskStatusPending:    false,
		TaskStatusSubmitted:  false,
		TaskStatusRunning:    false,
		TaskStatusProcessing: false,
		TaskStatusDone:       true,
		TaskStatusError:      true,
		TaskStatusTimeout:    true,
	}
	for status, want := range terminal {
		if got := status.IsTerminal(); got != want {
			t.Errorf("%q: IsTerminal() = %v, want %v", status, got, want)
		}
	}
}

func TestGetEmailStatus_ParsesTimeout(t *testing.T) {
	cli, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/email/getStatus" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id": "t1", "status": "timeout", "email": "a@example.test",
			"code": nil, "message": "TIMEOUT",
		})
	})

	st, err := cli.GetEmailStatus(context.Background(), "t1")
	if err != nil {
		t.Fatal(err)
	}
	if st.Status != TaskStatusTimeout || st.Message != "TIMEOUT" {
		t.Errorf("status=%q message=%q", st.Status, st.Message)
	}
	if st.Email != "a@example.test" || st.Code != "" {
		t.Errorf("email=%q code=%q", st.Email, st.Code)
	}
}

func TestWaitForResult_StopsOnFailedEmailTask(t *testing.T) {
	for _, final := range []TaskStatus{TaskStatusTimeout, TaskStatusError} {
		t.Run(string(final), func(t *testing.T) {
			calls := 0
			cli, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				calls++
				if calls == 1 {
					_ = json.NewEncoder(w).Encode(map[string]any{
						"id": "t1", "status": "wait", "email": "a@example.test",
					})
					return
				}
				_ = json.NewEncoder(w).Encode(map[string]any{
					"id": "t1", "status": string(final), "email": "a@example.test",
					"code": nil, "message": "TIMEOUT",
				})
			})

			// The wait's own deadline is far away: only a final status ends it.
			started := time.Now()
			res, err := cli.WaitForResult(context.Background(), "t1", ServiceEmail,
				30*time.Second, time.Millisecond)
			if err != nil {
				t.Fatal(err)
			}
			if elapsed := time.Since(started); elapsed > 5*time.Second {
				t.Errorf("wait did not stop on a final status: %v", elapsed)
			}
			st, ok := res.(*EmailStatusResponse)
			if !ok {
				t.Fatalf("unexpected type %T", res)
			}
			if st.Status != final || st.Message != "TIMEOUT" || st.Code != "" {
				t.Errorf("status=%q message=%q code=%q", st.Status, st.Message, st.Code)
			}
			if calls != 2 {
				t.Errorf("want 2 polls, got %d", calls)
			}
		})
	}
}
