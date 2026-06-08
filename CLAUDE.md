# CLAUDE.md

This file gives guidance to Claude Code (claude.ai/code) when working in this repository.

## What this is

`otcs-import` is a small Go command-line tool that walks a directory tree and generates OpenText Content Server XML import control files. It is a port of an older C# utility. The full picture, including build and usage, is in `README.md` — read it first.

## Onboarding a contributor new to the GitHub workflow

If the person you are helping writes code comfortably but is new to Git, the GitHub CLI (`gh`), or the branch-and-pull-request workflow, your job is to be their guide, not their autopilot. Walk them through one step at a time and explain what each command does before you run it, so they come away understanding the flow rather than just watching it happen.

The standard loop is: start from an up-to-date `main`, create a branch for your change, commit your work to that branch, push the branch, open a pull request, and merge the pull request once it looks right. This repository requires that changes land through a pull request — pushing directly to `main` is blocked — so the branch-and-PR path is the only way in, by design.

A good first session is to have them make a tiny, safe change such as fixing a typo or adding a comment, then drive the whole loop end to end with that change so the mechanics are concrete. Pause at each step. When you reach anything that deletes or rewrites history, such as deleting a branch or force-pushing, say plainly what it does and confirm before running it.

Two practical notes for this setup. The owner is `anderix` and the other collaborator is `akhileshak-cyber`; either can open and merge pull requests. And because `main` is protected, the first push of a new branch needs `git push -u origin <branch>` to create it on GitHub before a pull request can be opened.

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
