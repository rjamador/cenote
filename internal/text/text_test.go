package text

import (
	"reflect"
	"strings"
	"testing"
)

func TestLanguagesAreComplete(t *testing.T) {
	en, es := reflect.ValueOf(english), reflect.ValueOf(spanish)
	for i := range en.NumField() {
		name, a, b := en.Type().Field(i).Name, en.Field(i).String(), es.Field(i).String()
		if a == "" || b == "" {
			t.Errorf("%s is missing in a language", name)
		}
		if strings.Count(a, "%") != strings.Count(b, "%") {
			t.Errorf("%s has different verbs: %q and %q", name, a, b)
		}
	}
}

func TestFor(t *testing.T) {
	for locale, want := range map[string]*Messages{"es_MX.UTF-8": &spanish, "ES": &spanish, "en_US": &english, "C": &english, "": &english} {
		if For(locale) != want {
			t.Errorf("wrong language for %q", locale)
		}
	}
}
