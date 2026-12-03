package reports

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// belgrade is the shop's time zone; dates follow it.
var belgrade = func() *time.Location {
	if loc, err := time.LoadLocation("Europe/Belgrade"); err == nil {
		return loc
	}
	return time.FixedZone("CET", int(time.Hour/time.Second))
}()

// paraPerRSD: amounts are kept in para, 1/100 of a dinar.
const paraPerRSD = 100

// rsd formats an amount in para (1/100 RSD) the Serbian way: "4.790", or
// "4.790,50" when it has para.
func rsd(para int64) string {
	neg := para < 0
	if neg {
		para = -para
	}
	whole := strconv.FormatInt(para/paraPerRSD, 10)
	var b strings.Builder
	if neg {
		b.WriteByte('-')
	}
	for i, r := range whole {
		if i > 0 && (len(whole)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(r)
	}
	if rest := para % paraPerRSD; rest != 0 {
		fmt.Fprintf(&b, ",%02d", rest)
	}
	return b.String()
}
