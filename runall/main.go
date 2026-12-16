// Runall builds every bug, runs all the tests and saves the output in results/.
// It replaces the bash scripts. Run it from the go-bugs folder: go run ./runall
package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
)

const runs = 100

var leaked = regexp.MustCompile(`goroutineleak profile: total (\d+)`)

func build(bug string, race bool) (string, error) {
	name := bug
	args := []string{"build"}
	if race {
		name += "_race"
		args = append(args, "-race")
	}
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	path := filepath.Join("bin", name)
	out, err := exec.Command("go", append(args, "-o", path, "./"+bug)...).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("building %s: %v\n%s", name, err, out)
	}
	return path, nil
}

func run(path string, args ...string) (string, int) {
	cmd := exec.Command(path, args...)
	// By default the race detector waits 1 second at every exit.
	cmd.Env = append(os.Environ(), "GORACE=atexit_sleep_ms=10")
	out, _ := cmd.CombinedOutput()
	return string(out), cmd.ProcessState.ExitCode()
}

func check(err error) {
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func main() {
	if _, err := os.Stat("go.mod"); err != nil {
		fmt.Println("Open the go-bugs folder first (go.mod not found here)")
		os.Exit(1)
	}
	check(os.MkdirAll("bin", 0o755))
	check(os.MkdirAll("results", 0o755))

	info := fmt.Sprintf("%s\n%s %s/%s CPUs: %d\n", time.Now().Format(time.RFC1123),
		runtime.Version(), runtime.GOOS, runtime.GOARCH, runtime.NumCPU())
	var raw, table strings.Builder
	raw.WriteString(info)
	table.WriteString(info)
	say := func(format string, args ...any) {
		line := fmt.Sprintf(format+"\n", args...)
		fmt.Print(line)
		table.WriteString(line)
	}
	fmt.Print(info)

	say("\nBLOCKING BUGS, 1 run each")
	say("%-13s %-7s %-8s %-18s %s", "bug", "version", "mode", "deadlock_detector", "leaked")
	for _, bug := range []string{"b01_mutex", "b02_channel"} {
		path, err := build(bug, false)
		check(err)
		for _, version := range []string{"buggy", "fixed"} {
			for _, mode := range []string{"solo", "service"} {
				out, code := run(path, version, mode)
				fmt.Fprintf(&raw, "\n===== %s %s %s (exit %d)\n%s", bug, version, mode, code, out)
				detector, leak := "silent", "-"
				if strings.Contains(out, "all goroutines are asleep") {
					detector = "REPORTED"
				}
				if m := leaked.FindStringSubmatch(out); m != nil {
					leak = m[1]
				}
				say("%-13s %-7s %-8s %-18s %s", bug, version, mode, detector, leak)
			}
		}
	}

	say("\nNON-BLOCKING BUGS, %d runs each", runs)
	say("%-13s %-7s %-12s %s", "bug", "version", "wrong_runs", "race_reports")
	var raceErr error
	for _, bug := range []string{"b03_counter", "b04_withdraw", "b05_close", "b06_loopvar"} {
		normal, err := build(bug, false)
		check(err)
		race, err := build(bug, true)
		if err != nil {
			raceErr = err
		}
		for _, version := range []string{"buggy", "fixed"} {
			wrong, races := 0, 0
			for n := 1; n <= runs; n++ {
				out, code := run(normal, version)
				fmt.Fprintf(&raw, "\n===== %s %s normal run %d (exit %d)\n%s", bug, version, n, code, out)
				if code != 0 || strings.Contains(out, "WRONG") {
					wrong++
				}
				if raceErr == nil {
					out, code = run(race, version)
					fmt.Fprintf(&raw, "\n===== %s %s race run %d (exit %d)\n%s", bug, version, n, code, out)
					if strings.Contains(out, "WARNING: DATA RACE") {
						races++
					}
				}
			}
			reports := fmt.Sprintf("%d/%d", races, runs)
			if raceErr != nil {
				reports = "not tested"
			}
			say("%-13s %-7s %-12s %s", bug, version, fmt.Sprintf("%d/%d", wrong, runs), reports)
		}
	}

	check(os.WriteFile(filepath.Join("results", "raw.txt"), []byte(raw.String()), 0o644))
	check(os.WriteFile(filepath.Join("results", "summary.txt"), []byte(table.String()), 0o644))
	fmt.Println("\nSaved results/summary.txt and results/raw.txt")
	if raceErr != nil {
		fmt.Println("\nThe race detector could not be built. On Windows it needs gcc.")
		fmt.Println(raceErr)
	}
}
