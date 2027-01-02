package turns

import (
	"testing"
	"time"
)

const megabyte = 1 << 20

var now = time.Date(2026, 12, 28, 9, 0, 0, 0, time.UTC)

func waiting(id string, megabytes uint64, since time.Duration, needs ...string) Job {
	return Job{ID: id, What: id, Memory: megabytes * megabyte, Needs: needs, AskedAt: now.Add(-since)}
}

func started(id string, megabytes uint64, since time.Duration, needs ...string) Job {
	job := waiting(id, megabytes, since, needs...)
	at := now.Add(-since)
	job.StartedAt = &at
	return job
}

func onDisk(megabytes uint64, job Job) Job {
	job.Disk = megabytes * megabyte
	return job
}

func putFirst(job Job) Job {
	job.First = true
	return job
}

func by(session int, job Job) Job {
	job.Session = Process{PID: session}
	return job
}

func heldBy(session int, job Job) Job {
	job.Process = Process{PID: session}
	return job
}

func TestWhoCanStart(t *testing.T) {
	for name, test := range map[string]struct {
		free uint64
		jobs []Job
		want string
	}{
		"room for it":                           {1500, []Job{waiting("me", 1000, 0)}, ""},
		"some memory stays free":                {1499, []Job{waiting("me", 1000, 0)}, "needs 1000 MB, 999 MB can be given"},
		"beside a job that has settled":         {1500, []Job{started("build", 2000, 4*time.Minute), waiting("me", 1000, 0)}, ""},
		"a job that just started counts":        {2000, []Job{started("build", 1000, time.Minute), waiting("me", 1000, 0)}, "needs 1000 MB, 500 MB can be given"},
		"never less than nothing":               {100, []Job{waiting("me", 1000, 0)}, "needs 1000 MB, 0 MB can be given"},
		"behind one that starts now":            {1500, []Job{waiting("first", 600, time.Second), waiting("me", 600, 0)}, "needs 600 MB, 400 MB can be given"},
		"before one that does not fit":          {1500, []Job{started("build", 10, time.Hour), waiting("big", 4000, 4*time.Minute), waiting("me", 1000, 0)}, ""},
		"no longer once it has waited":          {1500, []Job{started("build", 10, time.Hour), waiting("big", 4000, 11*time.Minute), waiting("me", 1000, 0)}, "needs 1000 MB, 0 MB can be given"},
		"but when nothing runs":                 {1500, []Job{waiting("big", 4000, time.Hour), waiting("me", 1000, 0)}, ""},
		"what is held":                          {9000, []Job{started("walk", 0, time.Hour, "phone"), waiting("me", 100, 0, "port-3000", "phone")}, "phone is held by: walk"},
		"another thing is held":                 {9000, []Job{started("walk", 0, time.Hour, "phone"), waiting("me", 100, 0, "port-3000")}, ""},
		"held needs no memory":                  {0, []Job{waiting("me", 0, 0, "phone")}, ""},
		"what the one before is about to get":   {9000, []Job{waiting("walk", 0, time.Second, "phone"), waiting("me", 0, 0, "phone")}, "phone is kept for: walk"},
		"one stuck on the phone blocks none":    {1500, []Job{started("walk", 0, time.Hour, "phone"), waiting("next", 4000, time.Hour, "phone"), waiting("me", 1000, 0)}, ""},
		"a phone held frees no memory":          {1500, []Job{started("walk", 0, time.Hour, "phone"), waiting("big", 4000, time.Hour), waiting("me", 1000, 0)}, ""},
		"its session holds it":                  {9000, []Job{heldBy(7, started("walk", 0, time.Hour, "phone")), by(7, waiting("me", 0, 0, "phone"))}, ""},
		"another session holds it":              {9000, []Job{heldBy(7, started("walk", 0, time.Hour, "phone")), by(8, waiting("me", 0, 0, "phone"))}, "phone is held by: walk"},
		"a job of its session holds it":         {9000, []Job{heldBy(7, started("walk", 0, time.Hour, "phone")), by(7, heldBy(9, started("test", 0, time.Hour, "phone"))), by(7, waiting("me", 0, 0, "phone"))}, "phone is held by: test"},
		"the other need of a new wait":          {9000, []Job{started("walk", 0, time.Hour, "phone"), waiting("both", 0, time.Minute, "phone", "port"), waiting("me", 0, 0, "port")}, ""},
		"the other need of a long wait":         {9000, []Job{started("walk", 0, time.Hour, "phone"), waiting("both", 0, time.Hour, "phone", "port"), waiting("me", 0, 0, "port")}, "port is kept for: both"},
		"kept from the session it waits for":    {9000, []Job{heldBy(7, started("walk", 0, time.Hour, "phone")), waiting("both", 0, time.Hour, "phone", "port"), by(7, waiting("me", 0, 0, "port"))}, ""},
		"its session's turn hides no job":       {9000, []Job{by(7, heldBy(9, started("test", 0, time.Hour, "phone"))), heldBy(7, started("walk", 0, time.Hour, "phone")), by(7, waiting("me", 0, 0, "phone"))}, "phone is held by: test"},
		"the need of one that waits for memory": {1500, []Job{started("build", 10, time.Hour), waiting("big", 4000, 11*time.Minute, "phone"), waiting("me", 0, 0, "phone")}, "phone is kept for: big"},
		"kept through another wait":             {9000, []Job{heldBy(7, started("walk", 0, time.Hour, "phone")), waiting("both", 0, time.Hour, "phone", "port"), waiting("next", 0, time.Hour, "port", "db"), by(7, waiting("me", 0, 0, "db"))}, ""},
		"a job without needs holds nothing":     {9000, []Job{heldBy(7, started("tests", 10, time.Hour)), started("walk", 0, time.Hour, "phone"), waiting("both", 0, time.Hour, "phone", "port"), by(7, waiting("me", 0, 0, "port"))}, "port is kept for: both"},
		"behind one the user put first":         {1500, []Job{started("build", 10, time.Hour), putFirst(waiting("big", 4000, time.Minute)), waiting("me", 1000, 0)}, "needs 1000 MB, 0 MB can be given"},
		"room on the disk":                      {600, []Job{onDisk(1000, waiting("me", 100, 0))}, ""},
		"the disk is full":                      {600, []Job{onDisk(1001, waiting("me", 100, 0))}, "needs 1001 MB of disk, 1000 MB can be given"},
		"a job that just started fills it":      {9000, []Job{onDisk(600, started("build", 0, time.Minute)), onDisk(600, waiting("me", 0, 0))}, "needs 600 MB of disk, 400 MB can be given"},
		"the disk fills slowly":                 {9000, []Job{onDisk(600, started("build", 0, 14*time.Minute)), onDisk(600, waiting("me", 0, 0))}, "needs 600 MB of disk, 400 MB can be given"},
		"but not for ever":                      {9000, []Job{onDisk(600, started("build", 0, 16*time.Minute)), onDisk(600, waiting("me", 0, 0))}, ""},
		"behind one that waits for the disk":    {9000, []Job{onDisk(10, started("build", 0, time.Hour)), onDisk(4000, waiting("big", 100, time.Hour)), onDisk(1, waiting("me", 100, 0))}, "needs 1 MB of disk, 0 MB can be given"},
		"without disk, it goes before that one": {9000, []Job{onDisk(10, started("build", 0, time.Hour)), onDisk(4000, waiting("big", 100, time.Hour)), waiting("me", 100, 0)}, ""},
		"what it asks besides is kept for it":   {1500, []Job{onDisk(10, started("build", 0, time.Hour)), onDisk(4000, waiting("big", 600, time.Hour)), waiting("me", 600, 0)}, "needs 600 MB, 400 MB can be given"},
		"no running job gives disk back":        {9000, []Job{started("build", 10, time.Hour), onDisk(4000, waiting("big", 100, time.Hour)), onDisk(1000, waiting("me", 100, 0))}, ""},
		"unknown":                               {9000, nil, "it is not in the list"},
	} {
		t.Run(name, func(t *testing.T) {
			if got := waitsFor("me", test.jobs, room{int64(test.free) * megabyte, 1500 * megabyte}, now); got != test.want {
				t.Errorf("got %q, want %q", got, test.want)
			}
		})
	}
}
