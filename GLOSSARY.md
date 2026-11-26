# lazybd

A terminal dashboard over beads (`bd`), the issue tracker for AI agents. It lets a developer browse and steer the issues of one repository without leaving the terminal.

## Language

**Issue**:
One tracked item in a beads database, of any type (task, bug, feature, epic, ...).
_Avoid_: Ticket, bead, card

**Epic**:
An Issue of type epic, used to group other Issues beneath it.
_Avoid_: Project, milestone

**Child**:
An Issue that hangs directly beneath another Issue through beads' parent-child relationship. Children can have Children of their own.
_Avoid_: Subtask, sub-issue

**Top-level Epic**:
An Epic that is not the Child of any other Issue.
_Avoid_: Root epic

**No-epic Issue**:
An Issue that is neither an Epic nor a descendant of one.
_Avoid_: Orphan, loose issue

**Assignee**:
The single person or Agent an Issue is currently assigned to. An Issue has at most one.
_Avoid_: Owner, attendee

**Agent**:
An Assignee that is a Claude Code agent rather than a person, recognised by its name matching an agent definition available to the user.
_Avoid_: Bot, specialist

**Me**:
The identity beads acts as for the person running lazybd.
_Avoid_: Current user

**Ready**:
An Issue that beads reports as workable now, because nothing still open blocks it.
_Avoid_: Unblocked, available

**Closed**:
An Issue whose status is in beads' done category. Everything else is not Closed, whatever its status.
_Avoid_: Done, resolved
