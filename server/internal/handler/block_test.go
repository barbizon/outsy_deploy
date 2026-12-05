package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/outsy/server/internal/handler"
	"github.com/outsy/server/internal/model"
)

// mockBlocks holds blocks as [blocker, blocked] pairs.
type mockBlocks struct {
	pairs [][2]uuid.UUID
}

func (m *mockBlocks) Block(ctx context.Context, blockerID, blockedID uuid.UUID) error {
	m.pairs = append(m.pairs, [2]uuid.UUID{blockerID, blockedID})
	return nil
}
func (m *mockBlocks) Unblock(ctx context.Context, blockerID, blockedID uuid.UUID) error { return nil }
func (m *mockBlocks) List(ctx context.Context, blockerID uuid.UUID) ([]model.BlockedPerson, error) {
	return nil, nil
}
func (m *mockBlocks) Between(ctx context.Context, a, b uuid.UUID) (bool, error) {
	for _, p := range m.pairs {
		if (p[0] == a && p[1] == b) || (p[0] == b && p[1] == a) {
			return true, nil
		}
	}
	return false, nil
}
func (m *mockBlocks) PartedFrom(ctx context.Context, personID uuid.UUID) ([]uuid.UUID, error) {
	return nil, nil
}

func blockRequest(me, other uuid.UUID) *http.Request {
	body, _ := json.Marshal(model.BlockRequest{PersonID: other})
	return handler.WithTestAppEntity(httptest.NewRequest(http.MethodPost, "/blocks", bytes.NewReader(body)), "person", me)
}

func TestBlock(t *testing.T) {
	me, other := uuid.New(), uuid.New()
	blocks := &mockBlocks{}
	rec := httptest.NewRecorder()

	handler.NewBlockHandler(blocks).Block(rec, blockRequest(me, other))

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if len(blocks.pairs) != 1 || blocks.pairs[0] != [2]uuid.UUID{me, other} {
		t.Fatalf("unexpected blocks: %v", blocks.pairs)
	}
}

func TestBlock_Yourself(t *testing.T) {
	me := uuid.New()
	rec := httptest.NewRecorder()

	handler.NewBlockHandler(&mockBlocks{}).Block(rec, blockRequest(me, me))

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

// Neither side joins the other's spot, whoever did the blocking.
func TestRaiseSignal_Blocked(t *testing.T) {
	host, guest := uuid.New(), uuid.New()
	for name, pair := range map[string][2]uuid.UUID{"guest blocked host": {guest, host}, "host blocked guest": {host, guest}} {
		t.Run(name, func(t *testing.T) {
			h := handler.NewSignalHandler(&mockSignalRepo{}, spotOwnedBy(host))
			h.Blocks = &mockBlocks{pairs: [][2]uuid.UUID{pair}}
			body, _ := json.Marshal(model.RaiseSignalRequest{PersonID: guest, SpotID: uuid.New(), Lat: 32.08, Lng: 34.78})
			req := handler.WithTestAppEntity(httptest.NewRequest(http.MethodPost, "/signals", bytes.NewReader(body)), "person", guest)
			rec := httptest.NewRecorder()

			h.RaiseSignal(rec, req)

			if rec.Code != http.StatusNotFound {
				t.Fatalf("expected 404, got %d", rec.Code)
			}
		})
	}
}
