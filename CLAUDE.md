# CLAUDE.md

This file gives guidance to Claude Code (claude.ai/code) when working in this repository.

This repo's prose documents follow the fleet documentation standard in `~/notes/doc_standards.md`.

## What this is

`otcs-import` is a small Go command-line tool that walks a directory tree and generates OpenText Content Server XML import control files. It is a port of an older C# utility. The full picture, including build and usage, is in `README.md` — read it first.

## Setting up the tools (git, gh, and Go)

Before anything else, check what the contributor already has. Run `git --version`, `gh --version`, and `go version`. Only walk through installing the ones that are missing, and detect their operating system first so you give the right commands rather than a menu.

On macOS, Homebrew covers all three (`brew install git gh go`). On Debian or Ubuntu, `git` and `gh` come from apt (GitHub's CLI has its own apt repository — point them at <https://github.com/cli/cli/blob/trunk/docs/install_linux.md>), and Go is best installed from the official tarball at <https://go.dev/dl/> rather than the often-outdated distro package, since this repo targets Go 1.24. On Windows, `winget install Git.Git GitHub.cli GoLang.Go` is the one-liner. After `gh` is installed, have them run `gh auth login` and confirm with `gh auth status`; that single step also wires up git's credentials for pushing. Verify the whole setup at the end by re-running the three version commands.

## Onboarding a contributor new to the GitHub workflow

If the person you are helping writes code comfortably but is new to Git, the GitHub CLI (`gh`), or the branch-and-pull-request workflow, your job is to be their guide, not their autopilot. Walk them through one step at a time and explain what each command does before you run it, so they come away understanding the flow rather than just watching it happen.

The standard loop is: start from an up-to-date `main`, create a branch for your change, commit your work to that branch, push the branch, open a pull request, and merge the pull request once it looks right. This repository requires that changes land through a pull request — pushing directly to `main` is blocked — so the branch-and-PR path is the only way in, by design.

A good first session is to have them make a tiny, safe change such as fixing a typo or adding a comment, then drive the whole loop end to end with that change so the mechanics are concrete. Pause at each step. When you reach anything that deletes or rewrites history, such as deleting a branch or force-pushing, say plainly what it does and confirm before running it.

Two practical notes for this setup. The owner is `anderix` and the other collaborator is `akhileshak-cyber`; either can open and merge pull requests. And because `main` is protected, the first push of a new branch needs `git push -u origin <branch>` to create it on GitHub before a pull request can be opened.

## Learning Go coming from Java or C#

If the contributor is an experienced developer but new to Go, do not start them on a beginner tutorial — it will bore them. `docs/go-for-java-csharp.md` is a crash course written for exactly this person: it skips the basics they already own and focuses on where Go differs from Java and C#, anchored to this repository's own code. Use it as your teaching spine. Teach interactively and concretely: when a concept comes up, open the actual file in this repo that demonstrates it (`writer.go` for structs, methods, and constructors; the `if err != nil` pattern throughout for error handling; the two `ctime_*.go` files for build tags) and read the real code together rather than inventing toy examples. Match their pace — they will pick up syntax fast, so spend the time on the model shifts (errors as values, no inheritance, implicit interfaces, zero values), not on loops and variables.

## Quick reference: the GitHub flow

```bash
git checkout main
git pull

git checkout -b my-feature-branch

# make changes
git add .
git commit -m "message"

git push -u origin my-feature-branch

gh pr create --fill

gh pr list

gh pr merge <PR-number> --delete-branch
```

To throw a branch away instead of merging it:

```bash
git push origin --delete my-feature-branch   # delete the branch on GitHub
git branch -d my-feature-branch              # delete your local copy
```
