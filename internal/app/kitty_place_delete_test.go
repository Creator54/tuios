package app

import (
	"bytes"
	"fmt"
	"os"
	"testing"

	"tuios.dev/vt"
)

func newTestKittyPassthrough(t *testing.T) *KittyPassthrough {
	t.Helper()
	devnull, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = devnull.Close() })
	kp := newTestKitty(t, KittyPassthroughOptions{
		ForceEnable: true,
		Output:      devnull,
	})
	kp.enabled = true
	return kp
}

// TestForwardPlaceKeyedByHostID reproduces the transmit->place->delete-by-id
// flow (ratatui-image, timg). forwardPlace previously keyed its tracked
// placement by the guest image ID while every other path (and the by-id delete)
// keys by host ID, so a guest delete-by-id could not find the placement and
// RefreshAllPlacements kept re-emitting a=p forever. After placing then
// deleting an image by its guest id, no placement should remain.
func TestForwardPlaceKeyedByHostID(t *testing.T) {
	kp := newTestKittyPassthrough(t)
	winID := "test-window-id-abcdef12"

	const guestID uint32 = 5

	place := &vt.KittyCommand{Action: vt.KittyActionPlace, ImageID: guestID, Columns: 10, Rows: 5}
	kp.ForwardCommand(place, nil, winID, 0, 0, 80, 24, 0, 0, 0, 0, 0, false, nil)

	kp.mu.Lock()
	hostID, mapped := kp.imageIDMap[winID][guestID]
	placements := kp.placements[winID]
	keyedByHost := false
	for k := range placements {
		keyedByHost = keyedByHost || k.host == hostID
	}
	kp.mu.Unlock()

	if !mapped {
		t.Fatal("expected guest image id to be mapped to a host id after a=p")
	}
	if len(placements) != 1 {
		t.Fatalf("expected exactly one tracked placement, got %d", len(placements))
	}
	if !keyedByHost {
		t.Fatalf("placement must be keyed by host id %d, got keys %v", hostID, placementKeys(placements))
	}

	del := &vt.KittyCommand{Action: vt.KittyActionDelete, Delete: vt.KittyDeleteByID, ImageID: guestID}
	kp.ForwardCommand(del, nil, winID, 0, 0, 80, 24, 0, 0, 0, 0, 0, false, nil)

	kp.mu.Lock()
	remaining := len(kp.placements[winID])
	kp.mu.Unlock()

	if remaining != 0 {
		t.Errorf("BUG: delete-by-id left %d stale placement(s); RefreshAllPlacements would re-emit a=p forever", remaining)
	}
}

// Frame deletion during Awrit's resize cleanup must not erase the replacement
// canvas or a neighbouring pane. This wire regression catches the delete
// dispatcher's fallback, which the text-only E2E host cannot see.
func TestFrameDeleteKeepsReplacementAndNeighbour(t *testing.T) {
	for _, target := range []vt.KittyDeleteTarget{vt.KittyDeleteFrames, vt.KittyDeleteFramesFree} {
		t.Run(string(target), func(t *testing.T) {
			kp := newTestKittyPassthrough(t)
			forward := func(window, raw string) {
				cmd, err := vt.ParseKittyCommand([]byte(raw[3 : len(raw)-2]))
				if err != nil || cmd == nil {
					t.Fatalf("invalid command %q", raw)
				}
				kp.ForwardCommand(cmd, []byte(raw), window, 0, 0, 80, 24, 0, 0, 0, 0, 0, false, nil)
			}
			forward("pane-a", "\x1b_Ga=p,i=1,c=10,r=5\x1b\\")
			forward("pane-b", "\x1b_Ga=p,i=1,c=10,r=5\x1b\\")
			if len(kp.placements["pane-a"]) != 1 || len(kp.placements["pane-b"]) != 1 {
				t.Fatal("initial canvases not placed")
			}
			oldHost := kp.imageIDMap["pane-a"][1]
			forward("pane-a", "\x1b_Ga=d,d=A\x1b\\")
			forward("pane-a", "\x1b_Ga=p,i=2,c=10,r=5\x1b\\")
			kp.pendingOutput = nil
			forward("pane-a", fmt.Sprintf("\x1b_Ga=d,d=%c,i=1,r=2,q=2\x1b\\", target))
			if len(kp.placements["pane-a"]) != 1 || len(kp.placements["pane-b"]) != 1 {
				t.Fatalf("frame cleanup erased a canvas: A=%d B=%d", len(kp.placements["pane-a"]), len(kp.placements["pane-b"]))
			}
			// d=A already freed the old image: do not allocate a new host ID
			// merely to delete a frame on an image that no longer exists.
			if len(kp.pendingOutput) != 0 || kp.imageIDMap["pane-a"][1] != 0 {
				t.Fatalf("deleted image %d was resurrected: %q", oldHost, kp.pendingOutput)
			}
			// A frame delete of the current image is forwarded byte-for-byte
			// except for the pane-local image ID; its placement stays put.
			currentHost := kp.imageIDMap["pane-a"][2]
			kp.lastFrameHash["pane-a"] = map[uint32]uint32{currentHost: 123}
			forward("pane-a", fmt.Sprintf("\x1b_Ga=d,d=%c,i=2,r=2,q=2\x1b\\", target))
			want := fmt.Sprintf("\x1b_Ga=d,d=%c,i=%d,r=2,q=2\x1b\\", target, currentHost)
			if len(kp.lastFrameHash["pane-a"]) != 0 {
				t.Fatal("frame deletion kept stale retransmission hashes")
			}
			if !bytes.Equal(kp.pendingOutput, []byte(want)) || len(kp.placements["pane-a"]) != 1 {
				t.Fatalf("frame delete = %q, want %q with placement kept", kp.pendingOutput, want)
			}
		})
	}
}

func placementKeys(m map[placementKey]*PassthroughPlacement) []uint32 {
	keys := make([]uint32, 0, len(m))
	for k := range m {
		keys = append(keys, k.host)
	}
	return keys
}
