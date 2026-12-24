# Contributing

## What can you contribute?

#### 1. Feedback

Contributions in the form of feedback and issue is very much welcome. Might it be a suggestion, a bug report or maybe some questions that you have. It helps improving Kupo in the long run and these are probably the best kind of contributions to start with. See [About Issues/Discussions](#about-issues--discussion) below for guidelines.

Do not hesitate to upvote discussions or comments to show your interest!

#### 2. Code

Make sure you have the Go version named in `go.mod` or later [installed](https://go.dev/doc/install).

Every pull request must pass these checks, which CI runs and which you can run locally first:

| Check | CI job | Command |
| ----- | ------ | ------- |
| Tests (Go 1.26.x and 1.27.x) | `go-test` | `go test ./...` |
| Nil-safety analysis (Go 1.26.x) | `nilaway` | `nilaway ./...` |

Install [nilaway](https://github.com/uber-go/nilaway) with:

```
go install go.uber.org/nilaway/cmd/nilaway@latest
```

`nilaway` analyses test files too. In tests, use `require` instead of `assert` for checks that guard later indexing or dereferencing, such as the error from decoding into a slice, so the test stops before it can use a nil value.

`make test` runs the tests with `-race`, and `make format` formats the code.

## About Issues / Discussion

### :bug: How To Report A Bug

Open a [Bug Ticket](https://github.com/cardanosolutions/kupo/issues/new?template=bug.md).

### :bulb: How To Propose An Idea

Feel free to bring it as a [discussion [category: idea]](https://github.com/CardanoSolutions/kupo/discussions/new?category=ideas). Make sure to highlight your use case so we can understand the design space and agree on a solution.

> **Note** Ideally, follow this simple template:
>
> - What is your idea? Describe it in simple words. Provide a use case.
> - Why is it a good idea?
> - What is the current alternative and why is it not good enough?

### :question: How To Ask a Question

Create a [Q&A Discussion](https://github.com/CardanoSolutions/kupo/discussions/new?category=q-a)

> **Warning**
> Make sure to mark your question as _Answered_ once resolved!