package main

// std/cron (spec/std.md 58) against robfig/cron v3.0.1: parse, then the
// next 6 fire times from a start near a daylight saving change.

import (
	"fmt"
	"strings"
	"time"

	"github.com/robfig/cron/v3"
)

var cronZones = []string{"UTC", "America/New_York", "Europe/London", "America/Sao_Paulo",
	"Australia/Lord_Howe", "Asia/Kolkata", "Pacific/Chatham", "America/Santiago", "Europe/Berlin",
	"Asia/Tehran", "America/St_Johns", "Pacific/Apia"}

// transitions near which the starts fall (UTC unix seconds), per zone,
// found with Go's tzdata: the year's changes from 2024 to 2027
func transitions(loc *time.Location) []int64 {
	var out []int64
	t := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	_, off := t.In(loc).Zone()
	for ; t.Year() < 2028; t = t.Add(time.Hour) {
		if _, o := t.In(loc).Zone(); o != off {
			out = append(out, t.Unix())
			off = o
		}
	}
	return out
}

func (g *gen) cronField(lo, hi int, names []string) string {
	one := func() string {
		if names != nil && g.r.IntN(3) == 0 {
			k := g.r.IntN(len(names))
			s := names[k]
			if g.r.IntN(2) == 0 {
				s = strings.ToUpper(s)
			}
			return s
		}
		return fmt.Sprint(lo + g.r.IntN(hi-lo+1))
	}
	var parts []string
	for k := 1 + g.r.IntN(3); k > 0; k-- {
		var p string
		switch g.r.IntN(9) {
		case 0, 1:
			p = "*"
		case 2:
			p = "*/" + fmt.Sprint(1+g.r.IntN(hi-lo+1))
		case 3:
			p = one() + "-" + one()
		case 4:
			p = one() + "-" + one() + "/" + fmt.Sprint(1+g.r.IntN(5))
		case 5:
			p = one() + "/" + fmt.Sprint(1+g.r.IntN(10))
		case 6:
			p = "?"
		default:
			p = one()
		}
		parts = append(parts, p)
	}
	return strings.Join(parts, ",")
}

func (g *gen) cronSpec(sec bool) string {
	months := []string{"jan", "feb", "mar", "apr", "may", "jun", "jul", "aug", "sep", "oct", "nov", "dec"}
	days := []string{"sun", "mon", "tue", "wed", "thu", "fri", "sat"}
	if g.r.IntN(8) == 0 {
		return g.pick([]string{"@yearly", "@annually", "@monthly", "@weekly", "@daily", "@midnight", "@hourly",
			"@every 1h30m", "@every 90s", "@every 1s", "@every 500ms", "@every 1.5s", "@every 0s", "@every -1m",
			"@every 25h", "@every x", "@reboot", "@DAILY", "@every 1h0m0.9s"})
	}
	f := []string{g.cronField(0, 59, nil), g.cronField(0, 23, nil), g.cronField(1, 31, nil),
		g.cronField(1, 12, months), g.cronField(0, 6, days)}
	// mostly concrete minutes and hours so the fire times are sparse and
	// fall on the changes
	if g.r.IntN(2) == 0 {
		f[0] = g.pick([]string{"0", "30", "15", "0,30", "59"})
		f[1] = g.pick([]string{"0", "1", "2", "3", "1-3", "*", "23", "0,2"})
	}
	if sec {
		f = append([]string{g.cronField(0, 59, nil)}, f...)
	}
	s := strings.Join(f, " ")
	if g.r.IntN(6) == 0 {
		s = g.mutate(s, []string{"*", "/", "-", ",", "?", " ", "60", "0", "32", "13", "7", "x", "L", "#", "jan", "MON", "/0", "99999999999999999999"})
	}
	return s
}

func genCron(g *gen, n int) {
	type opt struct {
		bits int
		sec  bool
	}
	opts := []opt{{-1, false}, {-1, false}, {-1, false},
		{int(cron.Second | cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow | cron.Descriptor), true},
		{int(cron.SecondOptional | cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow), true},
		{int(cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.DowOptional | cron.Descriptor), false},
		{int(cron.Minute | cron.Hour | cron.Dom), false}}
	for i := 0; i < 25*n; i++ {
		zn := g.pick(cronZones)
		loc, err := time.LoadLocation(zn)
		if err != nil {
			panic(err)
		}
		o := opts[g.r.IntN(len(opts))]
		spec := g.cronSpec(o.sec)
		if o.bits >= 0 && !o.sec {
			// drop the fields the options leave out
			fs := strings.Fields(spec)
			if o.bits&int(cron.Dow) == 0 && len(fs) >= 5 {
				fs = fs[:3]
			}
			spec = strings.Join(fs, " ")
		}
		if g.r.IntN(8) == 0 {
			spec = g.pick([]string{"TZ=", "CRON_TZ="}) + g.pick(append(cronZones, "Nowhere/City", "")) + " " + spec
		}
		tr := transitions(loc)
		var start int64
		if len(tr) > 0 && g.r.IntN(4) != 0 {
			start = tr[g.r.IntN(len(tr))] + int64(g.r.IntN(4*3600)-3*3600)
		} else {
			start = time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC).Unix() + g.r.Int64N(4*365*86400)
		}
		var sched cron.Schedule
		if o.bits < 0 {
			sched, err = cron.ParseStandard(spec)
		} else {
			sched, err = cron.NewParser(cron.ParseOption(o.bits)).Parse(spec)
		}
		args := []string{spec, zn, fmt.Sprint(o.bits), fmt.Sprint(start)}
		if err != nil {
			f := []string{"E", err.Error()}
			if strings.Contains(spec, "@every") && strings.Contains(err.Error(), "failed to parse duration") {
				f[1] = SKIP
				g.add("cron", args, f)
				g.note("cron: the error text of an @every duration is Xo's Duration.parse text (spec/std.md 58)")
				continue
			}
			g.add("cron", args, f)
			continue
		}
		if ss, ok := sched.(*cron.SpecSchedule); ok && !strings.HasPrefix(spec, "TZ=") && !strings.HasPrefix(spec, "CRON_TZ=") {
			ss.Location = loc
		}
		f := []string{"OK"}
		t := time.Unix(start, 0).In(loc)
		for k := 0; k < 6; k++ {
			t = sched.Next(t)
			if t.IsZero() {
				f = append(f, "none")
				break
			}
			f = append(f, fmt.Sprint(t.Unix()))
		}
		g.add("cron", args, f)
	}
}
