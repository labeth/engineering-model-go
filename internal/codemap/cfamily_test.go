// ENGMODEL-OWNER-UNIT: FU-CODEMAP-INFERENCE
package codemap

import (
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/validate"
)

const cppSource = `// ENGMODEL-OWNER-UNIT: FU-FAUST-SIR
#include "sir_event.h"

namespace sir::detail {

// TRLC-LINKS: REQ-TC-001
// ENGMODEL-LINKS: FU-FAUST-SIR
template <typename T>
[[nodiscard]] static inline T *Pool<T>::take(int n) const {
  return nullptr;
}

/* TRLC-LINKS: REQ-TC-002 */
void Event::emit() {}

/**
 * Emits the event.
 * TRLC-LINKS: REQ-TC-003
 */
int
Event :: flush(void)
{
  return 0;
}

// TRLC-LINKS: REQ-TC-004
class Queue : public Base {
 public:
  // TRLC-LINKS: REQ-TC-005
  Queue() : n_(0) {}
  // TRLC-LINKS: REQ-TC-006
  ~Queue() {}
  // TRLC-LINKS: REQ-TC-007
  bool operator==(const Queue &o) const { return true; }
  Queue(const Queue &) = default;
  void declared_only();
  struct Node { int v; };
 private:
  int n_;
};

}  // namespace sir::detail

extern "C" {
// TRLC-LINKS: REQ-TC-008
int (*handler_for(int code))(int) { return 0; }
}

int unlinked(void) { return 1; }
`

// TRLC-LINKS: REQ-EMG-010
func TestScanCPPAttachesMarkersToFunctionDefinitions(t *testing.T) {
	symbols, diags := scanSource(t, "tools/faust-sir/src/sir_event.cpp", cppSource)
	type traced struct {
		ID    string
		Line  int
		Links []string
	}
	var got []traced
	for _, s := range symbols {
		got = append(got, traced{strings.TrimPrefix(s.TraceID, "CODE-TOOLS-FAUST-SIR-SRC-SIR-EVENT-CPP--"), s.Line, s.Implements})
	}
	// The constructor and the destructor share an automatic identifier, as
	// overloads do; a TRACE-ID marker names one apart.
	requireEqual(t, got, []traced{
		{"POOLTTAKE", 9, []string{"REQ-TC-001"}},
		{"EVENTEMIT", 14, []string{"REQ-TC-002"}},
		{"EVENTFLUSH", 20, []string{"REQ-TC-003"}},
		{"QUEUE", 27, []string{"REQ-TC-004"}},
		{"QUEUEQUEUE", 30, []string{"REQ-TC-005"}},
		{"QUEUEQUEUE", 32, []string{"REQ-TC-006"}},
		{"QUEUEOPERATOR", 34, []string{"REQ-TC-007"}},
		{"HANDLERFOR", 46, []string{"REQ-TC-008"}},
	})
	requireEqual(t, symbols[0].ModelLinks, []string{"FU-FAUST-SIR"})

	missing := requireDiag(t, diags, "code.missing_trlc_link")
	requireEqual(t, missing.Path, "tools/faust-sir/src/sir_event.cpp:49")
	requireEqual(t, len(diags), 1)
}

// TRLC-LINKS: REQ-EMG-010, REQ-EMG-192
func TestCPPDeclarationNames(t *testing.T) {
	decls, err := DeclarationsOf("src/sir_event.cpp", []byte(cppSource))
	if err != nil {
		t.Fatal(err)
	}
	type nameKind struct{ Name, Kind, Language string }
	var got []nameKind
	for _, d := range decls {
		got = append(got, nameKind{d.Name, d.Kind, d.Language})
	}
	requireEqual(t, got, []nameKind{
		{"Pool<T>::take", "function", "cpp"},
		{"Event::emit", "function", "cpp"},
		{"Event::flush", "function", "cpp"},
		{"Queue", "class", "cpp"},
		{"Queue::Queue", "function", "cpp"},
		{"Queue::~Queue", "function", "cpp"},
		{"Queue::operator==", "function", "cpp"},
		{"Queue::Queue", "function", "cpp"},
		{"Queue::Node", "struct", "cpp"},
		{"handler_for", "function", "cpp"},
		{"unlinked", "function", "cpp"},
	})
}

// TRLC-LINKS: REQ-EMG-010
func TestScanCAttachesMarkersAndRequiresFunctionLinks(t *testing.T) {
	source := `/* ENGMODEL-OWNER-UNIT: FU-DSP */
#include <stdint.h>

/* TRLC-LINKS: REQ-FW-001 */
static inline int32_t
mix(int32_t a, int32_t b)
{
	return a + b;
}

#ifdef HAVE_FAST
// TRLC-LINKS: REQ-FW-002
#endif
void fast_path(void) {}

int prototype_only(int x);

// TRLC-LINKS: REQ-FW-003
struct voice {
	int note;
};

typedef struct { int b; } anonymous_t;

void helper(void) {}
`
	symbols, diags := scanSource(t, "kernels/mix.c", source)
	requireEqual(t, len(symbols), 3)
	requireEqual(t, linksOf(symbols[0]), symbolLinks{TraceID: "CODE-KERNELS-MIX-C--MIX", Implements: []string{"REQ-FW-001"}})
	requireEqual(t, symbols[0].Line, 5)
	requireEqual(t, linksOf(symbols[1]), symbolLinks{TraceID: "CODE-KERNELS-MIX-C--FASTPATH", Implements: []string{"REQ-FW-002"}})
	requireEqual(t, linksOf(symbols[2]), symbolLinks{TraceID: "CODE-KERNELS-MIX-C--VOICE", Implements: []string{"REQ-FW-003"}})
	requireEqual(t, len(diags), 1)
	requireEqual(t, []string{diags[0].Code, diags[0].Path}, []string{"code.missing_trlc_link", "kernels/mix.c:25"})

	decls, err := DeclarationsOf("kernels/mix.c", []byte(source))
	if err != nil {
		t.Fatal(err)
	}
	requireEqual(t, declarationNames(publicToInternal(decls)), []string{"mix", "fast_path", "voice", "helper"})
	requireEqual(t, decls[0].Language, LanguageC)
}

// TRLC-LINKS: REQ-EMG-010
func TestScanCPPMarkerBeforePrototypeIsUnattached(t *testing.T) {
	source := "// TRLC-LINKS: REQ-TC-001\nint f(int x);\n"
	symbols, diags := scanSource(t, "api.h", source)
	requireEqual(t, len(symbols), 0)
	requireDiag(t, diags, "code.trace_unattached")
}

// TRLC-LINKS: REQ-EMG-010
func TestScanCPPHeaderSyntaxErrorIsAWarning(t *testing.T) {
	source := "// TRLC-LINKS: REQ-TC-001\nvoid ok(void) {}\nMACRO_DEFINES_A_FUNCTION(x) {{{\n"
	symbols, diags := scanSource(t, "macro.hpp", source)
	requireEqual(t, len(symbols) >= 1, true)
	d := requireDiag(t, diags, "code.parse_error")
	requireEqual(t, []any{d.Severity, strings.HasSuffix(d.Path, "/macro.hpp:3")}, []any{validate.SeverityWarning, true})
}

// TRLC-LINKS: REQ-EMG-010
func TestScanCSyntaxErrorInsideABodyIsNotReported(t *testing.T) {
	// A compiler extension inside a function body cannot hide a declaration.
	source := "// TRLC-LINKS: REQ-FW-001\nfloat mac(void) {\n  accum a = 0.0k;\n  return a;\n}\n"
	symbols, diags := scanSource(t, "dsp.c", source)
	requireEqual(t, len(symbols), 1)
	requireNoDiags(t, diags)
}

// TRLC-LINKS: REQ-EMG-010, REQ-EMG-061
func TestScanCFamilyUnderTestsIsTestOnly(t *testing.T) {
	symbols, diags := scanRoot(t, writeTree(t, map[string]string{
		"tests/corpus/fir.c": "int fir(int x) { return x; }\n",
		"tests/corpus/bad.c": "static pm float coeffs[4];\n",
		"tests/harness.cpp":  "// TRLC-LINKS: REQ-TC-001\nint main() { return 0; }\n",
	}))
	requireNoDiags(t, diags)
	requireEqual(t, len(symbols), 1)
	requireEqual(t, []bool{symbols[0].TestOnly, symbols[0].IsTest}, []bool{true, false})
}

// TRLC-LINKS: REQ-EMG-010
func TestCFamilyExtensionsAreScanned(t *testing.T) {
	for ext, language := range map[string]string{
		".c": "c", ".h": "cpp", ".hh": "cpp", ".hpp": "cpp", ".hxx": "cpp", ".cc": "cpp", ".cpp": "cpp", ".cxx": "cpp", ".CPP": "cpp",
	} {
		symbols, _ := scanSource(t, "f"+ext, "// TRLC-LINKS: REQ-TC-001\nvoid f(void) {}\n")
		requireEqual(t, len(symbols), 1)
		got, ok := DeclarationLanguageForPath("f" + ext)
		requireEqual(t, []any{got, ok}, []any{language, true})
		if _, ok := LanguageForPath("f" + ext); ok {
			t.Errorf("LanguageForPath(f%s) must stay false: the health engine does not read C or C++", ext)
		}
	}
}

// TRLC-LINKS: REQ-EMG-010
func TestRequirementIDsMayHaveSeveralSegments(t *testing.T) {
	for id, valid := range map[string]bool{
		"REQ-EMG-010": true, "REQ-YD-HLR-001": true, "REQ-A-B-C-7": true,
		"REQ-EMG": false, "REQ--1": false, "REQ-YD-HLR-": false, "req-yd-1": false, "REQ-YD-HLR-001 */": false,
	} {
		if validRequirementID(id) != valid {
			t.Errorf("validRequirementID(%q) = %v, want %v", id, !valid, valid)
		}
	}
}

// TRLC-LINKS: REQ-EMG-010
func TestMarkerValueEndsAtBlockCommentEnd(t *testing.T) {
	v, ok := markerValue("/* TRLC-LINKS: REQ-A-1, REQ-A-2 */", "TRLC-LINKS:")
	requireEqual(t, []any{v, ok}, []any{"REQ-A-1, REQ-A-2", true})
}

// publicToInternal turns public declarations into internal ones for declarationNames.
func publicToInternal(decls []Declaration) []declaration {
	out := make([]declaration, 0, len(decls))
	for _, d := range decls {
		out = append(out, declaration{Name: d.Name, Line: d.Line})
	}
	return out
}
