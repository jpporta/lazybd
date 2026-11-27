#!/bin/sh
# Creates the seeded beads database that lazybd's tests run against.
#
# Usage: scripts/seed-db.sh [DIR]
#
# DIR must not exist or be empty; when omitted a fresh temporary directory is
# created. The directory becomes its own git repository with its own .beads,
# so bd never falls back to an enclosing repository's database. The path of
# the seeded directory is printed on the last line of standard output.
#
# Shapes produced (ids are fixed so tests and recordings can name them):
#
#   seed-a      Top-level Epic, open, with a markdown description (headings,
#               a list and a code block)
#   seed-a.1      task claimed by Me (in_progress)
#   seed-a.2      Epic inside an Epic
#   seed-a.2.1      task assigned to the Agent "go-backend-engineer", with comments
#   seed-a.2.2      task, unassigned, blocked by seed-a.2.1
#   seed-a.3      task, Closed
#   seed-a.4      task, Closed, with a Child that is not Closed
#   seed-a.4.1      task, open
#   seed-b      Top-level Epic, Closed, with only Closed Children
#   seed-b.1      task, Closed
#   seed-b.2      task, Closed through the custom status "shipped", whose
#                 category is done
#   seed-c      No-epic bug assigned to the person "Riley Reviewer", labelled,
#               with an external reference, notes and comments; blocks seed-d
#   seed-d      No-epic chore, unassigned, blocked by seed-c, with a
#               description longer than a terminal is tall
#
# Custom statuses, configured out of name order: "shipped" (category done),
# then "awaiting" (category frozen), which no Issue has.
#
# Me is the seeded repository's git user.name, "Dana Seed": with BEADS_ACTOR
# unset, that is the string bd writes as assignee when the user claims an Issue.
set -eu

ME_NAME="Dana Seed"
ME_EMAIL="dana.seed@example.invalid"

dir="${1:-}"
if [ -z "$dir" ]; then
	dir="$(mktemp -d "${TMPDIR:-/tmp}/lazybd-seed.XXXXXX")"
fi
mkdir -p "$dir"
if [ -n "$(ls -A "$dir")" ]; then
	echo "seed-db: $dir is not empty" >&2
	exit 1
fi
dir="$(cd "$dir" && pwd -P)"

# Nothing from the caller's environment may point bd at another database or
# override the identity the seed relies on.
unset BEADS_DIR BEADS_DB BEADS_ACTOR
export BD_NON_INTERACTIVE=1 NO_COLOR=1

cd "$dir"
git init -q
git config user.name "$ME_NAME"
git config user.email "$ME_EMAIL"
git commit -q --allow-empty -m "seed"

bd init --non-interactive --quiet --skip-agents --skip-hooks --prefix seed >/dev/null

# Refuse to continue unless bd resolved the database inside the seed directory.
case "$(bd where)" in
*"$dir/.beads"*) ;;
*)
	echo "seed-db: bd resolved a database outside $dir:" >&2
	bd where >&2
	exit 1
	;;
esac

bd config set status.custom "shipped:done,awaiting:frozen" >/dev/null

create() { bd create --silent "$@" >/dev/null; }

create --id seed-a -t epic -p 1 "Checkout redesign" \
	-d "Rebuild the checkout flow.

## Goals

- Fewer steps
- Clearer errors

## Rollout

\`\`\`sh
make deploy-checkout
\`\`\`"
create --parent seed-a -t task "Collapse address and payment steps"
create --parent seed-a -t epic "Payment providers"
create --parent seed-a.2 -t task "Add card provider"
create --parent seed-a.2 -t task "Add wallet provider"
create --parent seed-a -t task "Remove legacy coupon field"
create --parent seed-a -t task "Audit checkout copy"
create --parent seed-a.4 -t task "Translate checkout copy"

create --id seed-b -t epic -p 3 "Onboarding tour"
create --parent seed-b -t task "Write tour steps"
create --parent seed-b -t task "Ship tour"

create --id seed-c -t bug -p 0 -l ui,regression --external-ref gh-42 \
	-a "Riley Reviewer" "Totals overflow on narrow screens" \
	-d "The order total wraps under the button below 360px."
create --id seed-d -t chore -p 4 "Update screenshots in the README" \
	-d "$(
		printf 'Retake every screenshot in the README.\n\n'
		for n in $(seq 1 40); do printf -- '- Screenshot %d\n' "$n"; done
		printf '\nCommit them in one change.'
	)"

# Me claims an Issue the way the user would: no --actor, no BEADS_ACTOR.
bd update seed-a.1 --claim >/dev/null
bd update seed-a.2.1 --assignee go-backend-engineer --status in_progress >/dev/null

bd update seed-c --notes "Only Safari is affected." >/dev/null

bd dep add seed-a.2.2 seed-a.2.1 >/dev/null
bd dep add seed-d seed-c >/dev/null

bd comments add seed-a.2.1 "Started on the card provider adapter." >/dev/null
# bd orders comments by time to the second; keep these two apart so their
# order is the same on every run.
sleep 1
bd comments add seed-a.2.1 "Adapter done; tests next." >/dev/null
bd comments add seed-c "Reproduced on an iPhone SE." >/dev/null

bd close seed-a.3 --reason "Coupons moved to the cart." >/dev/null
bd close seed-a.4 --force --reason "Copy audited; translation tracked below." >/dev/null
bd close seed-b.1 >/dev/null
bd update seed-b.2 --status shipped >/dev/null
bd close seed-b --force --reason "Tour shipped." >/dev/null

echo "$dir"
