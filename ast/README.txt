See [[./doc.go]] for documentation.

To create a railroad diagram from the CLI:

	go run ./cmd/dice ast --diagram | railroad -o index.html -w && python -m http.server 8000

To-do:

- use Walk for evaluation
- determine recursion/depth limiters
- isResolvable test for nested expressions
