package main

import (
	"encoding/json"
	"path/filepath"

	"github.com/schubydoo/claustrum/internal/rpc"
)

// The file retired.json in the run folder lists earlier daemon instances that ended. A
// start of 13047a51 reads it once (measured on Linux). Then server.capabilities shows its
// good entries as endedInstances (measured on Linux). 13047a51 wrote no such file in any
// measured row, so claustrum writes none. pastinstances_linux.go reads the file. This file judges its bytes.

// retiredName is the name of the file beside the socket (13047a51, measured on Linux).
const retiredName = "retired.json"

// pastInstancesShown is the most entries that endedInstances shows (13047a51, measured on
// Linux for 12 good entries). That they are the last ones by place is claustrum's own.
const pastInstancesShown = 8

// pastReason is the one reason of an entry that is shown (13047a51, measured on Linux).
const pastReason = "unattended_limit"

// readPastInstancesAtStart reads retired.json beside socket once, at the start, also with
// no host settings file. No file, a folder, a FIFO, any link and a file of mode 0000 give
// no list (13047a51, measured on Linux). No line is logged for a good file, garbage, an
// object, an empty file, mode 0000, a folder, a FIFO, a link and a file above 64 KiB
// (measured on Linux). Claustrum's own, not measured: the file is read beside any socket.
func readPastInstancesAtStart(socket string) []rpc.PastInstance {
	b, err := readRetiredFile(filepath.Join(filepath.Dir(socket), retiredName))
	if err != nil {
		return nil
	}
	return pastInstancesFrom(b)
}

// pastInstancesFrom gives the good entries of the bytes b, at most pastInstancesShown
// (measured on Linux). The order of the file and the last ones by place are claustrum's own. The file holds one JSON object whose member ended is
// a list. Garbage, an empty file and an object with no ended give no list (13047a51,
// measured on Linux). A good entry has the reason pastReason, a limitMinutes from 15 to
// 43200, an at above 0 and an instanceId of 32 lowercase hexadecimal characters. The rows
// dropped 14, 43201, an at of 0 and a short, an upper-case and a non-hex id. They kept 15,
// 43199, 43200 and an at of 1 (measured on Linux). The cap counts the good entries only,
// and a file with no good entry gives no list (measured on Linux). With no list the member
// is absent (claustrum's own: the row did not tell that from a null member).
//
// Claustrum's own, not measured: a negative at and a longer id drop the entry. A member of
// a wrong JSON type drops its entry. Keys match exactly.
func pastInstancesFrom(b []byte) []rpc.PastInstance {
	var top map[string]json.RawMessage
	if json.Unmarshal(b, &top) != nil {
		return nil
	}
	var list []json.RawMessage
	if json.Unmarshal(top["ended"], &list) != nil {
		return nil
	}
	var out []rpc.PastInstance
	for _, raw := range list {
		if p, ok := goodPastInstance(raw); ok {
			out = append(out, p)
		}
	}
	if len(out) > pastInstancesShown {
		out = out[len(out)-pastInstancesShown:]
	}
	return out
}

// goodPastInstance decodes one entry and tests it (see pastInstancesFrom).
func goodPastInstance(raw json.RawMessage) (rpc.PastInstance, bool) {
	var m map[string]json.RawMessage
	var p rpc.PastInstance
	if json.Unmarshal(raw, &m) != nil ||
		json.Unmarshal(m["instanceId"], &p.ID) != nil ||
		json.Unmarshal(m["reason"], &p.Reason) != nil ||
		json.Unmarshal(m["limitMinutes"], &p.Minutes) != nil ||
		json.Unmarshal(m["at"], &p.At) != nil {
		return rpc.PastInstance{}, false
	}
	ok := isLowerHex32(p.ID) && p.Reason == pastReason &&
		p.Minutes >= hostLimitLow && p.Minutes <= hostLimitHigh && p.At > 0
	return p, ok
}

// isLowerHex32 tells whether s is 32 lowercase hexadecimal characters.
func isLowerHex32(s string) bool {
	if len(s) != 32 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}
