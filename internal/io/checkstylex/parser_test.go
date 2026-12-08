package checkstylex

import (
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	input := `<?xml version="1.0" encoding="UTF-8"?>
<checkstyle version="8.0">
  <file name="/home/ci/repo/src/main.go">
    <error line="10" column="1" severity="error" message="Missing godoc" source="com.check.GoDoc"/>
    <error line="20" column="5" severity="warning" message="Line too long" source="com.check.LineLength"/>
  </file>
  <file name="/home/ci/repo/src/util.go">
    <error line="5" column="1" severity="info" message="Unused import" source="com.check.Import"/>
  </file>
</checkstyle>`

	violations, err := Parse(strings.NewReader(input))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if len(violations) != 3 {
		t.Fatalf("Parse() returned %d violations, want 3", len(violations))
	}

	want := []Violation{
		{"/home/ci/repo/src/main.go", 10, 1, "error", "Missing godoc", "com.check.GoDoc"},
		{"/home/ci/repo/src/main.go", 20, 5, "warning", "Line too long", "com.check.LineLength"},
		{"/home/ci/repo/src/util.go", 5, 1, "info", "Unused import", "com.check.Import"},
	}
	for i, w := range want {
		v := violations[i]
		if v != w {
			t.Errorf("violations[%d] = %+v, want %+v", i, v, w)
		}
	}
}

func TestParse_fileWithNoErrors(t *testing.T) {
	// A <file> element with zero <error> children must contribute no violations.
	input := `<checkstyle version="8.0">
  <file name="/src/clean.go"></file>
  <file name="/src/other.go">
    <error line="1" column="1" severity="error" message="oops" source="src"/>
  </file>
</checkstyle>`
	violations, err := Parse(strings.NewReader(input))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if len(violations) != 1 {
		t.Errorf("Parse() returned %d violations, want 1 (the file with no errors produces none)", len(violations))
	}
	if violations[0].File != "/src/other.go" {
		t.Errorf("violations[0].File = %q, want /src/other.go", violations[0].File)
	}
}

func TestParse_columnDefaultsToZero(t *testing.T) {
	// The column attribute is optional; its absence must yield Column == 0.
	input := `<checkstyle version="8.0">
  <file name="src/main.go">
    <error line="5" severity="error" message="no column attr" source="src"/>
  </file>
</checkstyle>`
	violations, err := Parse(strings.NewReader(input))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if len(violations) != 1 {
		t.Fatalf("Parse() returned %d violations, want 1", len(violations))
	}
	if violations[0].Column != 0 {
		t.Errorf("Column = %d, want 0 when attribute is absent", violations[0].Column)
	}
}

func TestParse_doctypeRejected(t *testing.T) {
	// DOCTYPE declarations must be rejected to prevent entity-related attacks.
	input := `<?xml version="1.0"?>
<!DOCTYPE foo [<!ENTITY xxe SYSTEM "file:///etc/passwd">]>
<checkstyle version="8.0"></checkstyle>`
	_, err := Parse(strings.NewReader(input))
	if err == nil {
		t.Fatal("Parse() expected error for DOCTYPE declaration, got nil")
	}
	if !strings.Contains(err.Error(), "DOCTYPE") {
		t.Errorf("Parse() error = %v, want it to mention DOCTYPE", err)
	}
}

func TestParseEmpty(t *testing.T) {
	input := `<?xml version="1.0" encoding="UTF-8"?><checkstyle version="8.0"></checkstyle>`
	violations, err := Parse(strings.NewReader(input))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if len(violations) != 0 {
		t.Errorf("Parse() returned %d violations, want 0", len(violations))
	}
}

func TestParseInvalidXML(t *testing.T) {
	_, err := Parse(strings.NewReader("not xml"))
	if err == nil {
		t.Fatal("Parse() expected error for invalid XML, got nil")
	}
	if !strings.Contains(err.Error(), "parse checkstyle XML") {
		t.Errorf("Parse() error = %v, want it to contain 'parse checkstyle XML'", err)
	}
}
