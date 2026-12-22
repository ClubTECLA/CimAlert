package exportacion

import (
	"testing"
	"time"
)

func TestTextoSeguro(t *testing.T) {
	casos := map[string]string{
		"":                       "",
		"Centro":                 "Centro",
		"Av. 5 -Norte":           "Av. 5 -Norte",
		`=HYPERLINK("http://x")`: `'=HYPERLINK("http://x")`,
		"+52 664":                "'+52 664",
		"-Norte":                 "'-Norte",
		"@SUMA":                  "'@SUMA",
		"\t=1+1":                 "'\t=1+1",
		"\r=1+1":                 "'\r=1+1",
		"'-Norte":                "''-Norte",
		"Ávila":                  "Ávila",
	}
	for entra, want := range casos {
		if got := TextoSeguro(entra); got != want {
			t.Errorf("TextoSeguro(%q) = %q, want %q", entra, got, want)
		}
	}
}

// Tijuana tiene horario de verano: UTC-8 en enero y UTC-7 en junio.
func TestZonaTijuana_HorarioDeVerano(t *testing.T) {
	for mes, want := range map[time.Month]string{time.January: "00:30", time.June: "01:30"} {
		if got := time.Date(2026, mes, 10, 8, 30, 0, 0, time.UTC).In(ZonaTijuana).Format("15:04"); got != want {
			t.Errorf("08:30 UTC en %s = %s, want %s", mes, got, want)
		}
	}
}
