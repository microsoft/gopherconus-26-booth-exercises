# GopherCon Booth: GitHub Copilot Exercises 🎪

Six self-contained Go exercises that need no external dependencies and show off different Copilot capabilities. Scenarios 1–5 take **3–5 minutes** each; Scenario 6 is a more substantial Agent mode exercise. Run all commands from the repository root.

---

## Scenario 1: "Fix the Bug" 🐛
**Copilot skill:** Debugging & reasoning

**Starter code** (`scenario-01/main.go`):
```go
package main

import "fmt"

// FizzBuzz should print Fizz for multiples of 3, Buzz for 5, FizzBuzz for both.
func FizzBuzz(n int) string {
	if n%3 == 0 {
		return "Fizz"
	} else if n%5 == 0 {
		return "Buzz"
	} else if n%3 == 0 && n%5 == 0 {
		return "FizzBuzz"
	}
	return fmt.Sprint(n)
}

func main() {
	for i := 1; i <= 15; i++ {
		fmt.Println(FizzBuzz(i))
	}
}
```

**Instructions:** Run `go run ./scenario-01` — notice `15` prints `Fizz`, not `FizzBuzz`.

**Prompt to try:**
> This FizzBuzz prints 'Fizz' instead of 'FizzBuzz' for 15. Why, and how do I fix it?

**Learning:** Copilot spots that the `&&` case is unreachable because it's checked last.

---

## Scenario 2: "Write the Tests" ✅
**Copilot skill:** Test generation

**Starter code** (`scenario-02/stringutil.go`):
```go
package stringutil

import "strings"

// Reverse returns its argument string reversed rune-wise left to right.
func Reverse(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

// IsPalindrome reports whether s reads the same forwards and backwards.
func IsPalindrome(s string) bool {
	s = strings.ToLower(s)
	return s == Reverse(s)
}
```

**Instructions:** Open the file, then ask Copilot Chat:

**Prompt to try:**
> Write table-driven tests for these functions, including Japanese text, emoji, and empty-string edge cases. The functions operate rune-wise and palindrome matching is case-insensitive but punctuation-sensitive.

**Learning:** Idiomatic Go table-driven tests appear instantly. Run `go test ./scenario-02`.

---

## Scenario 3: "Explain This Code" 🔍
**Copilot skill:** Code comprehension

**Starter code** (`scenario-03/worker.go`):
```go
package main

import (
	"fmt"
	"sync"
)

type result struct {
	workerID int
	input    int
	square   int
}

func main() {
	jobs := make(chan int, 100)
	results := make(chan result, 100)
	var wg sync.WaitGroup

	for workerID := 1; workerID <= 3; workerID++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for job := range jobs {
				results <- result{workerID: id, input: job, square: job * job}
			}
		}(workerID)
	}

	for i := 1; i <= 9; i++ {
		jobs <- i
	}
	close(jobs)

	go func() {
		wg.Wait()
		close(results)
	}()

	for result := range results {
		fmt.Printf("worker %d: %d squared = %d\n", result.workerID, result.input, result.square)
	}
}
```

**Instructions:** Run `go run ./scenario-03`. The result order may change between runs because the workers execute concurrently.

**Prompt to try:**
> Explain how this worker pool works, step by step. Why do we close(jobs) and wait before closing results?

**Learning:** Great for newcomers to Go concurrency — Copilot walks through channels, WaitGroups, and goroutine lifecycles.

---

## Scenario 4: "Build a Feature from a Comment" ⚡
**Copilot skill:** Code generation from intent

**Starter code** (`scenario-04/temp.go`):
```go
package main

import "fmt"

// TODO: implement CelsiusToFahrenheit and FahrenheitToCelsius

func main() {
	fmt.Println("Temperature converter")
	// TODO: read a value + unit from os.Args and print the converted result
}
```

**Instructions:** Put your cursor under a TODO and let inline suggestions (Tab) do the work, or ask Chat.

**Prompt to try:**
> Implement both conversion functions and wire up main to accept two command-line arguments: a value and a case-insensitive unit (`C` or `F`). Print a helpful usage message for invalid input.

**Try it:** Run `go run ./scenario-04 25 C`. The output should include `25.00 C = 77.00 F`.

**Learning:** Shows inline completion + `os.Args` parsing + idiomatic error handling.

---

## Scenario 5: "Refactor for Quality" 🛠️
**Copilot skill:** Refactoring

**Starter code** (`scenario-05/orders.go`):
```go
package main

import "fmt"

func processOrder(items []string, prices []float64, quantities []int) {
	total := 0.0
	for i := 0; i < len(items); i++ {
		total = total + prices[i]*float64(quantities[i])
	}
	fmt.Println("Total: " + fmt.Sprintf("%f", total))
}

func main() {
	processOrder([]string{"pen", "book"}, []float64{1.5, 12.0}, []int{3, 2})
}
```

**Prompt to try:**
> Refactor this to use a `LineItem` struct, return `(float64, error)` instead of printing, and reject negative prices or quantities.

**Learning:** Copilot introduces a proper `LineItem` struct, cleaner API design, and Go error conventions.

---

## Scenario 6: "Build a Service with Agent Mode" 🤖
**Copilot skill:** Autonomous planning, implementation, testing, and validation

This scenario starts with a runnable but incomplete conference registration API.
Its contract spans routing, JSON handling, concurrent state, error behavior,
tests, documentation, and graceful shutdown.

**Instructions:** Open `scenario-06/REQUIREMENTS.md`, open Copilot Chat, and
select **Conference API Builder** from the agent picker. This custom agent is
defined in `.github/agents/conference-api-builder.agent.md` and comes with the
tools, boundaries, workflow, and validation steps for this exercise. Use this
prompt:

> Implement Scenario 6 according to REQUIREMENTS.md.

Watch the agent inspect multiple files, choose an implementation structure,
write and revise code, run tests, and react to failures. Before accepting the
changes, review its diff and ask why it chose its synchronization strategy.

**Try it:** After the agent finishes, run `go run ./scenario-06` and exercise
the API from another terminal:

```sh
curl http://localhost:8080/sessions
curl -X POST http://localhost:8080/sessions/go-agents/registrations \
	-H 'Content-Type: application/json' \
	-d '{"attendee":"Gopher"}'
```

**Learning:** Agent mode can take ownership of a repository-level outcome,
coordinate changes across files, use terminal feedback, and verify its own work.
The human still reviews the design, tests, and resulting behavior.

---

## Want to keep going? 💬

Got questions, ideas, or a workflow you want to try with Copilot? Stop by and chat with the booth staff — we’d love to help you explore next steps, troubleshoot, or talk through how Copilot can fit into your Go development workflow.

