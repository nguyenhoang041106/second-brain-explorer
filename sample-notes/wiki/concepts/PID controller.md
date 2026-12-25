---
tags: [concept]
updated: 2026-10-08
---
# PID controller

A controller with three parts that add up to one correction.

- **P** reacts to the error now.
- **I** reacts to error that has built up.
- **D** reacts to how fast the error changes.

Start with P only. Add D to calm the overshoot, and I last to remove the remaining offset. Background: [[Control theory basics]] and [[Feedback loop]].
