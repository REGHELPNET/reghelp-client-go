package reghelp

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"
	"time"
)

// pushBody is the shape a real Telegram notification arrives in.
var pushBody = map[string]any{
	"aps": map[string]any{
		"alert":           map[string]any{"title": "Telegram", "body": "Login code: 12345"},
		"mutable-content": float64(1),
	},
	"msg_id":  "7",
	"from_id": "777000",
}

func onePush() map[string]any {
	return map[string]any{
		"id":     "t1",
		"status": "done",
		"pushes": []any{map[string]any{
			"receivedAt": "2026-12-13T05:25:57.127Z",
			"pushType":   8,
			"messageId":  "236aabe8",
			"payload":    pushBody,
		}},
		"pushesUntil":  "2026-12-13T05:26:43.046Z",
		"pushesClosed": "window",
		"pushesCount":  1,
	}
}

func TestGetPushes_ReadsItsOwnEndpoint(t *testing.T) {
	var seen string
	cli, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		seen = r.URL.Path
		_ = json.NewEncoder(w).Encode(onePush())
	})

	received, err := cli.GetPushes(context.Background(), "t1")
	if err != nil {
		t.Fatal(err)
	}
	if seen != "/push/getPushes" {
		t.Errorf("path = %q", seen)
	}
	if received.Status != string(TaskStatusDone) {
		t.Errorf("status = %q", received.Status)
	}
	if !received.Listened() || !received.Finished() || received.Dropped() != 0 {
		t.Errorf("listened=%v finished=%v dropped=%d",
			received.Listened(), received.Finished(), received.Dropped())
	}
	if len(received.Pushes) != 1 {
		t.Fatalf("pushes = %d", len(received.Pushes))
	}
	body := received.Pushes[0]
	if body.PushType != 8 || body.MessageID != "236aabe8" {
		t.Errorf("type=%d id=%q", body.PushType, body.MessageID)
	}
	if body.ReceivedAt.Location() != time.UTC || body.ReceivedAt.Year() != 2026 {
		t.Errorf("receivedAt = %v", body.ReceivedAt)
	}
	alert, ok := body.Payload["aps"].(map[string]any)
	if !ok || alert["mutable-content"] != float64(1) {
		t.Errorf("payload = %#v", body.Payload)
	}
}

func TestGetPushes_NoWindowMeansNobodyListened(t *testing.T) {
	cli, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"id": "t2", "status": "done", "pushesCount": 0})
	})

	received, err := cli.GetPushes(context.Background(), "t2")
	if err != nil {
		t.Fatal(err)
	}
	if received.Listened() || received.Finished() || len(received.Pushes) != 0 {
		t.Errorf("listened=%v finished=%v pushes=%d",
			received.Listened(), received.Finished(), len(received.Pushes))
	}
}

func TestGetPushes_CountReportsDroppedBodies(t *testing.T) {
	cli, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id":     "t3",
			"status": "done",
			"pushes": []any{map[string]any{
				"receivedAt": "2026-12-13T05:25:57.127Z",
				"messageId":  "a1",
				"payload":    map[string]any{"raw": "AAEC"},
			}},
			"pushesUntil": "2026-12-13T05:26:43.046Z",
			"pushesCount": 9,
		})
	})

	received, err := cli.GetPushes(context.Background(), "t3")
	if err != nil {
		t.Fatal(err)
	}
	if received.Dropped() != 8 {
		t.Errorf("dropped = %d", received.Dropped())
	}
	if received.Pushes[0].PushType != 0 || received.Pushes[0].Payload["raw"] != "AAEC" {
		t.Errorf("entry = %#v", received.Pushes[0])
	}
}

func TestGetPushes_UnknownStatusStillReads(t *testing.T) {
	cli, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"id": "t4", "status": "unknown", "pushesCount": 0})
	})

	received, err := cli.GetPushes(context.Background(), "t4")
	if err != nil {
		t.Fatalf("a status the client does not know must not break the read: %v", err)
	}
	if received.Status != "unknown" {
		t.Errorf("status = %q", received.Status)
	}
}

func TestGetPushes_503IsAFailedReadNotALostRequest(t *testing.T) {
	calls := 0
	cli, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.URL.Path != "/push/getPushes" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		if calls < 3 {
			writeUnavailable(w, "")
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"id": "t5", "status": "done", "pushesCount": 0})
	}, WithMaxRetries(3))

	if _, err := cli.GetPushes(context.Background(), "t5"); err != nil {
		t.Fatal(err)
	}
	if calls != 3 {
		t.Errorf("calls = %d, want the read repeated", calls)
	}
}

func TestWaitForPush_ReturnsOnTheFirstNotification(t *testing.T) {
	polls := 0
	cli, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		polls++
		if polls < 3 {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id":          "t6",
				"status":      "done",
				"pushes":      []any{},
				"pushesUntil": "2026-12-13T05:26:43.046Z",
				"pushesCount": 0,
			})
			return
		}
		_ = json.NewEncoder(w).Encode(onePush())
	})

	received, err := cli.WaitForPush(context.Background(), "t6", 5*time.Second, time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	if polls != 3 || len(received.Pushes) != 1 {
		t.Errorf("polls=%d pushes=%d", polls, len(received.Pushes))
	}
}

func TestWaitForPush_StopsAtOnceWhenNothingCanArrive(t *testing.T) {
	closedPolls := 0
	cli, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		closedPolls++
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id":           "t7",
			"status":       "done",
			"pushes":       []any{},
			"pushesUntil":  "2026-12-13T05:26:43.046Z",
			"pushesClosed": "window",
			"pushesCount":  0,
		})
	})
	received, err := cli.WaitForPush(context.Background(), "t7", 5*time.Second, time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	if closedPolls != 1 || !received.Finished() {
		t.Errorf("polls=%d finished=%v", closedPolls, received.Finished())
	}

	openPolls := 0
	cli2, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		openPolls++
		_ = json.NewEncoder(w).Encode(map[string]any{"id": "t8", "status": "done", "pushesCount": 0})
	})
	received2, err := cli2.WaitForPush(context.Background(), "t8", 5*time.Second, time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	if openPolls != 1 || received2.Listened() {
		t.Errorf("polls=%d listened=%v", openPolls, received2.Listened())
	}
}

func TestWaitForPush_TimesOutWhileTheWindowIsOpenAndEmpty(t *testing.T) {
	cli, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id":          "t9",
			"status":      "done",
			"pushes":      []any{},
			"pushesUntil": "2026-12-13T05:26:43.046Z",
			"pushesCount": 0,
		})
	})

	_, err := cli.WaitForPush(context.Background(), "t9", 30*time.Millisecond, time.Millisecond)
	if !errors.Is(err, ErrTimeout) {
		t.Fatalf("want ErrTimeout, got %v", err)
	}
}

func TestWaitForPush_A503DoesNotEndTheWait(t *testing.T) {
	calls := 0
	cli, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls < 3 {
			writeUnavailable(w, "")
			return
		}
		_ = json.NewEncoder(w).Encode(onePush())
	})

	received, err := cli.WaitForPush(context.Background(), "t10", 5*time.Second, time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	if calls < 3 || len(received.Pushes) != 1 {
		t.Errorf("calls=%d pushes=%d", calls, len(received.Pushes))
	}
}
