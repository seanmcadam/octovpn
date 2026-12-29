// SPDX-License-Identifier: GPL-2.0-only

package wire

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func strconvFormatInt(n int64) string   { return strconv.FormatInt(n, 10) }
func strconvFormatUint(n uint64) string { return strconv.FormatUint(n, 10) }

type manifestFile struct {
	Protocol    string           `json:"protocol"`
	WireVersion int              `json:"wire_version"`
	Vectors     []manifestVector `json:"vectors"`
}

type manifestVector struct {
	Name     string          `json:"name"`
	Protocol string          `json:"protocol"`
	Hex      string          `json:"hex"`
	File     string          `json:"file"`
	Expect   json.RawMessage `json:"expect"`
}

type expectBody struct {
	Decode map[string]any `json:"decode"`
	Reject *struct {
		ErrorCode string `json:"error_code"`
		Reason    string `json:"reason"`
	} `json:"reject"`
}

func TestConformanceManifest(t *testing.T) {
	dir := wireDir(t)
	raw, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var man manifestFile
	if err := json.Unmarshal(raw, &man); err != nil {
		t.Fatal(err)
	}
	if len(man.Vectors) == 0 {
		t.Fatal("manifest has no vectors")
	}
	var accepted, rejected int
	for _, vec := range man.Vectors {
		vec := vec
		t.Run(vec.Name, func(t *testing.T) {
			frame := loadVector(t, dir, vec)
			var expect expectBody
			dec := json.NewDecoder(bytes.NewReader(vec.Expect))
			dec.UseNumber()
			if err := dec.Decode(&expect); err != nil {
				t.Fatal(err)
			}
			var dst Frame
			err := Decode(&dst, frame)
			switch {
			case expect.Reject != nil:
				rejected++
				if err == nil {
					t.Fatalf("expected reject %s", expect.Reject.ErrorCode)
				}
				var we *Error
				if !errors.As(err, &we) {
					t.Fatalf("error %v is not *wire.Error", err)
				}
				if string(we.Code) != expect.Reject.ErrorCode {
					t.Fatalf("code %s, want %s (%v)", we.Code, expect.Reject.ErrorCode, err)
				}
			case expect.Decode != nil:
				accepted++
				if err != nil {
					t.Fatalf("decode: %v", err)
				}
				checkDecode(t, dst, expect.Decode)
				buf := make([]byte, MaxFrameSize)
				n, err := Encode(buf, &dst)
				if err != nil {
					t.Fatalf("re-encode: %v", err)
				}
				if !bytes.Equal(buf[:n], frame) {
					t.Fatalf("round-trip mismatch\n got %x\nwant %x", buf[:n], frame)
				}
			default:
				t.Fatal("vector has neither decode nor reject")
			}
		})
	}
	t.Logf("vectors %d accept %d reject %d", len(man.Vectors), accepted, rejected)
}

func loadVector(t *testing.T, dir string, vec manifestVector) []byte {
	t.Helper()
	hexstr := vec.Hex
	if vec.File != "" {
		raw, err := os.ReadFile(filepath.Join(dir, vec.File))
		if err != nil {
			t.Fatal(err)
		}
		fileHex := strings.Join(strings.Fields(string(raw)), "")
		if hexstr != "" && !strings.EqualFold(hexstr, fileHex) {
			t.Fatalf("hex field does not match file %s", vec.File)
		}
		hexstr = fileHex
	}
	hexstr = strings.Join(strings.Fields(hexstr), "")
	b, err := hex.DecodeString(hexstr)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func checkDecode(t *testing.T, f Frame, expect map[string]any) {
	t.Helper()
	got := decodedMap(f)
	checkMap(t, "", expect, got)
}

func checkMap(t *testing.T, prefix string, expect, got map[string]any) {
	t.Helper()
	for key, want := range expect {
		have, ok := got[key]
		if !ok {
			t.Errorf("%s%s missing", prefix, key)
			continue
		}
		switch w := want.(type) {
		case map[string]any:
			hm, ok := have.(map[string]any)
			if !ok {
				t.Errorf("%s%s: got %T", prefix, key, have)
				continue
			}
			checkMap(t, prefix+key+".", w, hm)
		case []any:
			hs, ok := have.([]any)
			if !ok {
				t.Errorf("%s%s: got %T", prefix, key, have)
				continue
			}
			if len(hs) != len(w) {
				t.Errorf("%s%s: len %d want %d", prefix, key, len(hs), len(w))
				continue
			}
			for i := range w {
				wm, wok := w[i].(map[string]any)
				hm, hok := hs[i].(map[string]any)
				if wok && hok {
					checkMap(t, prefix+key+".", wm, hm)
					continue
				}
				if !equalJSON(w[i], hs[i]) {
					t.Errorf("%s%s[%d]: got %#v want %#v", prefix, key, i, hs[i], w[i])
				}
			}
		default:
			if !equalJSON(want, have) {
				t.Errorf("%s%s: got %#v want %#v", prefix, key, have, want)
			}
		}
	}
}

func equalJSON(want, have any) bool {
	switch w := want.(type) {
	case json.Number:
		return w.String() == numberString(have)
	case float64:
		return w == asFloat(have)
	case bool:
		h, ok := have.(bool)
		return ok && w == h
	case string:
		h, ok := have.(string)
		return ok && w == h
	}
	return false
}

func numberString(v any) string {
	switch n := v.(type) {
	case json.Number:
		return n.String()
	case int:
		return json.Number(itoa(int64(n))).String()
	case uint8:
		return itoa(int64(n))
	case uint16:
		return itoa(int64(n))
	case uint32:
		return itoa(int64(n))
	case uint64:
		return uitoa(n)
	case int64:
		return itoa(n)
	default:
		return ""
	}
}

func asFloat(v any) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case int:
		return float64(n)
	case uint64:
		return float64(n)
	default:
		return -1
	}
}

func itoa(n int64) string {
	return json.Number(strconvFormatInt(n)).String()
}

func uitoa(n uint64) string {
	return strconvFormatUint(n)
}

func decodedMap(f Frame) map[string]any {
	out := map[string]any{
		"version":        int(f.Version),
		"type":           int(f.Type),
		"type_name":      f.Type.Name(),
		"flags":          int(f.Flags),
		"path_id":        int(f.PathID),
		"header_length":  int(f.HeaderLen),
		"packet_id":      f.PacketID,
		"timestamp_us":   f.Timestamp,
		"session":        f.Session,
		"payload_length": int(f.PayloadLen),
		"auth_ext":       int(f.AuthExt),
	}
	if f.Flags.ReservedNonzero() {
		out["flags_reserved_nonzero"] = true
	}
	if f.ReservedPayloadNonzero() {
		out["reserved_payload_nonzero"] = true
	}
	switch f.Type {
	case TypeData:
		out["data"] = map[string]any{"bytes_hex": hex.EncodeToString(f.Data)}
	case TypePing, TypePong:
		out["ping"] = map[string]any{
			"sequence": f.Ping.Sequence,
			"reserved": f.Ping.Reserved,
		}
	case TypeClose:
		out["close"] = map[string]any{
			"code":     int(f.Close.Code),
			"reserved": int(f.Close.Reserved),
		}
	case TypeMTUProbe, TypeMTUProbeAck:
		out["mtuprobe"] = map[string]any{
			"sequence":    f.MTUProbe.Sequence,
			"direction":   int(f.MTUProbe.Direction),
			"reserved":    int(f.MTUProbe.Reserved),
			"probed_size": int(f.MTUProbe.ProbedSize),
			"padding_hex": hex.EncodeToString(f.MTUProbe.Padding),
		}
	case TypeLoopProbe:
		out["loopprobe"] = map[string]any{
			"generator_sequence": f.Loop.GeneratorSequence,
			"send_timestamp_us":  f.Loop.SendTimestamp,
		}
	case TypeLoopReply:
		out["loopreply"] = map[string]any{
			"generator_sequence": f.Loop.GeneratorSequence,
			"send_timestamp_us":  f.Loop.SendTimestamp,
		}
	case TypeFragment:
		var ext TLV
		for _, tlv := range f.Extensions {
			if tlv.Type == ExtFragment {
				ext = tlv
				break
			}
		}
		out["fragment"] = map[string]any{
			"extension_type":     int(ext.Type),
			"extension_flags":    int(ext.Flags),
			"extension_critical": ext.Critical(),
			"extension_length":   int(ext.Length),
			"offset":             int(f.Fragment.Offset),
			"original_length":    int(f.Fragment.OriginalLength),
			"fragment_flags":     int(f.Fragment.Flags),
			"more_fragments":     f.Fragment.More(),
			"reserved":           int(f.Fragment.Reserved),
			"reserved2":          int(f.Fragment.Reserved2),
			"bytes_hex":          hex.EncodeToString(f.Fragment.Bytes),
		}
	case TypeHello:
		out["hello"] = map[string]any{
			"wire_version":             int(f.Hello.WireVersion),
			"min_wire_version":         int(f.Hello.MinWireVersion),
			"flags":                    int(f.Hello.Flags),
			"implementation_id_length": len(f.Hello.ImplementationID),
			"software_version_length":  len(f.Hello.SoftwareVersion),
			"reserved":                 int(f.Hello.Reserved),
			"protocol_major":           int(f.Hello.ProtocolMajor),
			"protocol_minor":           int(f.Hello.ProtocolMinor),
			"protocol_patch":           int(f.Hello.ProtocolPatch),
			"reserved2":                f.Hello.Reserved2,
			"features":                 f.Hello.Features,
			"node_id_hex":              hex.EncodeToString(f.Hello.NodeID[:]),
			"nonce":                    f.Hello.Nonce,
			"implementation_id":        f.Hello.ImplementationID,
			"software_version":         f.Hello.SoftwareVersion,
		}
	case TypeHelloAck:
		out["helloack"] = map[string]any{
			"wire_version":             int(f.HelloAck.WireVersion),
			"min_wire_version":         int(f.HelloAck.MinWireVersion),
			"flags":                    int(f.HelloAck.Flags),
			"verdict_present":          f.HelloAck.VerdictPresent(),
			"reject":                   f.HelloAck.Reject(),
			"defer":                    f.HelloAck.Defer(),
			"implementation_id_length": len(f.HelloAck.ImplementationID),
			"software_version_length":  len(f.HelloAck.SoftwareVersion),
			"reason_length":            len(f.HelloAck.Reason),
			"protocol_major":           int(f.HelloAck.ProtocolMajor),
			"protocol_minor":           int(f.HelloAck.ProtocolMinor),
			"protocol_patch":           int(f.HelloAck.ProtocolPatch),
			"agreed_major":             int(f.HelloAck.AgreedMajor),
			"agreed_minor":             int(f.HelloAck.AgreedMinor),
			"agreed_patch":             int(f.HelloAck.AgreedPatch),
			"reject_code":              int(f.HelloAck.RejectCode),
			"reserved":                 f.HelloAck.Reserved,
			"features":                 f.HelloAck.Features,
			"agreed_features":          f.HelloAck.AgreedFeatures,
			"node_id_hex":              hex.EncodeToString(f.HelloAck.NodeID[:]),
			"nonce":                    f.HelloAck.Nonce,
			"implementation_id":        f.HelloAck.ImplementationID,
			"software_version":         f.HelloAck.SoftwareVersion,
			"reason":                   f.HelloAck.Reason,
		}
	}
	if len(f.Extensions) > 0 {
		exts := make([]any, 0, len(f.Extensions))
		for _, tlv := range f.Extensions {
			item := map[string]any{
				"type":           int(tlv.Type),
				"flags":          int(tlv.Flags),
				"critical":       tlv.Critical(),
				"length":         int(tlv.Length),
				"padding_length": len(tlv.Padding),
			}
			if len(tlv.Value) > 0 {
				item["value_hex"] = hex.EncodeToString(tlv.Value)
			}
			exts = append(exts, item)
		}
		out["extensions"] = exts
	}
	return out
}
