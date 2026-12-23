package url

import "testing"

func TestParse(t *testing.T){
	const uri = "https://github.com/francisco-filho"

	got, err := Parse(uri)
	if err != nil {
		t.Fatalf(
			"Parse(%q), err=%q\n", uri, err,
		)
	}

	want := &URL{Scheme: "https", Host: "github.com", Path: "francisco-filho", }

	if *got != *want {
		t.Errorf(
			"Parse(%q)\nwant %#v\n, got %#v\n",
			uri, want, got,
		)
	}
}

func TestParseWithoutPath(t *testing.T){
	const uri = "https://github.com"

	got, err := Parse(uri)

	if err != nil {
		t.Errorf("Parse(%q): err=%q", uri, err)
	}

	want := &URL{
		Scheme: "https",
		Host: "github.com",
		Path: "",
	}

	if *got != *want {
		t.Errorf("Parse(%q):\nwant:%#v\ngot:%#v\n", uri, want, got)
	}
}

func TestURLString(t *testing.T){
	u := &URL{Scheme: "https", Host: "github.com", Path: "francisco-filho", }

	got := u.String()
	want := "https://github.com/francisco-filho"

	if got != want {
		t.Fatalf(
			"String() => Want: %q - Got: %q\n", want, got,
		)
	}
}
