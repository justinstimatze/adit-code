# Code-quality metrics for AI agents are mostly file size, and file size is a small part of the bill

*2026-12-22.*

adit-code scored source files on the structural properties often blamed for making AI coding agents slow or expensive: nesting depth, parameter counts, ambiguous names ("grep noise"), how many files import a file ("blast radius"), single-consumer imports and import cycles. We checked those scores against what agents actually do, on two independent datasets. Two results came out.

## 1. With file size held fixed, the structural metrics predict nothing

**SWE-rebench OpenHands trajectories** (one open model, Qwen3-Coder; 2,844 files in 50 repos). File length predicts how many tool calls agents spend on a file: median per-repo Spearman +0.50, positive in 49 of 50 repos. Each structural metric also correlates on its own (nesting +0.34, params +0.29, grep noise +0.17, blast radius +0.12), but all of them grow with file size. With size held fixed, their median partial correlations fall to between −0.02 and +0.05, positive in about half the repos.

**569 Claude Code sessions on one developer's machine** (Oct–Dec 2026, 12 code projects with at least 30 files). Line count predicts what a file costs the agent, counting cache reads at their discounted price: median per-project Spearman +0.45, positive in 12 of 12. That figure includes the cost of file content being re-sent on later turns. With lines held fixed: nesting +0.02, params +0.02, grep noise +0.05, blast radius −0.02.

An independent pre-registered study from CodeScene and Lund University (arXiv 2610.21914) found the same thing for its own Code Health score. Its link to token cost disappeared once the size of the scored files was taken into account.

The reason is mechanical. Agents read files in pages, so a longer file takes more reads and puts more tokens into the context. Cost per line is roughly flat across file sizes. Big files cost more because there is more to read, not because they are harder to understand.

## 2. File reads are about 3% of what an agent costs

In those same Claude Code sessions, file reads accounted for **about 3% of context cost**. That includes their content carried through later turns, priced as input + 1.25 × cache creation + 0.1 × cache read. If every Bash command that mixes a file read with other output were counted as a file read, it would be about 5%. Most of the spend goes to the conversation itself, to other tool output and to subagents.

So splitting files, even where it works, acts on a small part of the bill. The one case report of a large saving (Fowler/Thoughtworks: a 17k-line file split by domain, −83% input tokens per change) is an outlier, and a simple size limit catches files like that.

## What adit-code does now

v0.3.0 gates on file size only: by default, `enforce` and `--diff` fail when a file crosses 3,000 lines or drops a size grade. It still reports the structural metrics, which can show where to split a large file, but they no longer fail CI unless a threshold is set. No further development is planned.

## Caveats

- Both datasets are observational. No study has yet split files and re-run the same tasks.
- Tokens in the Claude Code analysis are estimated as characters ÷ 4, which probably undercounts code.
- Only 43% of read cost could be tied to a file still present in a git repo.
- The Claude Code data comes from one machine whose agent fleets read heavily through Bash. A single developer working interactively may see a different read share.
- The outcome measured is cost. Neither dataset can show whether structure affects correctness, such as wrong edits.

## Reproduce

- SWE-rebench: `cmd/swe-bench-validate/` in adit-code (commands in `CLAUDE.md`).
- Claude Code transcripts: not published. The analysis ran on one developer's private session logs, which hold other projects' code and prompts.
