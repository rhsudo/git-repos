#!/usr/bin/env bash
set -euo pipefail

# e2e.sh — End-to-end integration test for git-repos CLI
# Creates local git repos in /tmp and tests every command and feature.

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
TEST_DIR="/tmp/git-repos-e2e-$$"
REMOTE_BARE="$TEST_DIR/remote.git"
REMOTE_WORK="$TEST_DIR/remote-work"
PROJECT="$TEST_DIR/project"
BINARY="$SCRIPT_DIR/bin/git-repos"

pass=0
fail=0

cleanup() {
  rm -rf "$TEST_DIR"
}
trap cleanup EXIT

assert_eq() {
  local desc="$1" expected="$2" actual="$3"
  if [[ "$expected" == "$actual" ]]; then
    echo "  PASS: $desc"
    pass=$((pass + 1))
  else
    echo "  FAIL: $desc"
    echo "    expected: $expected"
    echo "    actual:   $actual"
    fail=$((fail + 1))
  fi
}

assert_contains() {
  local desc="$1" expected="$2" actual="$3"
  if [[ "$actual" == *"$expected"* ]]; then
    echo "  PASS: $desc"
    pass=$((pass + 1))
  else
    echo "  FAIL: $desc"
    echo "    expected to contain: $expected"
    echo "    actual: $actual"
    fail=$((fail + 1))
  fi
}

assert_file_exists() {
  local desc="$1" path="$2"
  if [[ -e "$path" ]]; then
    echo "  PASS: $desc"
    pass=$((pass + 1))
  else
    echo "  FAIL: $desc (file not found: $path)"
    fail=$((fail + 1))
  fi
}

assert_dir_exists() {
  local desc="$1" path="$2"
  if [[ -d "$path" ]]; then
    echo "  PASS: $desc"
    pass=$((pass + 1))
  else
    echo "  FAIL: $desc (directory not found: $path)"
    fail=$((fail + 1))
  fi
}

assert_dir_not_exists() {
  local desc="$1" path="$2"
  if [[ ! -d "$path" ]]; then
    echo "  PASS: $desc"
    pass=$((pass + 1))
  else
    echo "  FAIL: $desc (directory should not exist: $path)"
    fail=$((fail + 1))
  fi
}

# Helper to run the CLI inside the project directory
run() {
  (cd "$PROJECT" && "$BINARY" "$@" 2>&1)
}

# Build binary
echo "=== Building binary ==="
(cd "$SCRIPT_DIR" && go build -o "$BINARY" .)

# Setup: create a local bare git repo with commits on main and a tag
echo ""
echo "=== Setting up local test repos ==="
mkdir -p "$TEST_DIR"
git init --bare "$REMOTE_BARE" 2>/dev/null

git clone "$REMOTE_BARE" "$REMOTE_WORK" 2>/dev/null
(
  cd "$REMOTE_WORK"
  echo "hello world" > README.md
  git add README.md
  git commit -m "initial commit" >/dev/null
  git push origin main 2>/dev/null
  git tag v1.0.0
  git push origin v1.0.0 2>/dev/null
  echo "updated" > README.md
  git add README.md
  git commit -m "update readme" >/dev/null
  git push origin main 2>/dev/null
)

# =========================================================
echo ""
echo "=== Test: init ==="
mkdir -p "$PROJECT"
(cd "$PROJECT" && git init >/dev/null 2>&1)

output=$(run init)
assert_contains "init creates .gitrepos" "Initialized .gitrepos" "$output"
assert_file_exists ".gitrepos file exists" "$PROJECT/.gitrepos"

# =========================================================
echo ""
echo "=== Test: add with version (unit-level, uses https URL) ==="
output=$(run add -r "https://github.com/example/repo" -v main -l lib-test)
assert_contains "add reports success" "Added entry to .gitrepos" "$output"
content=$(cat "$PROJECT/.gitrepos")
assert_contains "entry written" "main lib-test" "$content"

# =========================================================
echo ""
echo "=== Test: add without version ==="
output=$(run add -r "https://github.com/example/repo2" -l lib-test2)
assert_contains "add without version reports success" "Added entry to .gitrepos" "$output"
last_line=$(tail -1 "$PROJECT/.gitrepos")
assert_contains "versionless entry ends with local path" "lib-test2" "$last_line"
field_count=$(echo "$last_line" | sed 's/^-[?!] //' | awk '{print NF}')
assert_eq "versionless entry has 3 fields" "3" "$field_count"

# =========================================================
# Now set up .gitrepos with local bare repo URL for apply/clean testing
echo ""
echo "=== Test: apply (clone from local repo) ==="
cat > "$PROJECT/.gitrepos" <<EOF
-? $REMOTE_BARE * main lib-a
-? $REMOTE_BARE * main lib-b
EOF

output=$(run apply)
assert_contains "apply clones lib-a" "lib-a: Cloned" "$output"
assert_contains "apply clones lib-b" "lib-b: Cloned" "$output"
assert_dir_exists "lib-a directory created" "$PROJECT/lib-a"
assert_dir_exists "lib-b directory created" "$PROJECT/lib-b"
assert_dir_exists "lib-a has .git" "$PROJECT/lib-a/.git"
assert_dir_exists "lib-b has .git" "$PROJECT/lib-b/.git"

# =========================================================
echo ""
echo "=== Test: marker files created ==="
assert_file_exists "lib-a has marker file" "$PROJECT/lib-a/.gitrepos"
assert_file_exists "lib-b has marker file" "$PROJECT/lib-b/.gitrepos"
marker_a=$(cat "$PROJECT/lib-a/.gitrepos")
assert_contains "lib-a marker starts with +" "+ " "$marker_a"
assert_contains "lib-a marker has version 'main'" "main" "$marker_a"
marker_b=$(cat "$PROJECT/lib-b/.gitrepos")
assert_contains "lib-b marker starts with +" "+ " "$marker_b"

# =========================================================
echo ""
echo "=== Test: git-exclude updated ==="
exclude_content=$(cat "$PROJECT/.git/info/exclude")
assert_contains "exclude has lib-a marker" "lib-a/.gitrepos" "$exclude_content"
assert_contains "exclude has lib-b marker" "lib-b/.gitrepos" "$exclude_content"

# =========================================================
echo ""
echo "=== Test: root .gitrepos timestamps ==="
first_line=$(head -1 "$PROJECT/.gitrepos")
assert_contains "first line has timestamp" "[" "$first_line"

# =========================================================
echo ""
echo "=== Test: apply (idempotent, up to date) ==="
output=$(run apply)
assert_contains "lib-a already up to date" "lib-a: Already up to date" "$output"
assert_contains "lib-b already up to date" "lib-b: Already up to date" "$output"

# =========================================================
echo ""
echo "=== Test: apply --dry-run shows status ==="
output=$(run apply --dry-run)
assert_contains "dry-run shows up to date" "Would be up to date" "$output"

# =========================================================
echo ""
echo "=== Test: apply detects version change ==="
cat > "$PROJECT/.gitrepos" <<EOF
-? $REMOTE_BARE * v1.0.0 lib-a
-? $REMOTE_BARE * main lib-b
EOF

output=$(run apply --dry-run)
assert_contains "dry-run detects update needed" "Would update" "$output"

output=$(run apply)
assert_contains "apply updates lib-a" "lib-a: Updated to v1.0.0" "$output"

marker_a=$(cat "$PROJECT/lib-a/.gitrepos")
assert_contains "lib-a marker updated to v1.0.0" "v1.0.0" "$marker_a"

# =========================================================
echo ""
echo "=== Test: apply deletes removed entries ==="
cat > "$PROJECT/.gitrepos" <<EOF
-? $REMOTE_BARE * v1.0.0 lib-a
EOF

output=$(run apply --dry-run)
assert_contains "dry-run shows deletion" "Would delete" "$output"

output=$(run apply)
assert_contains "apply reports deletion" "lib-b: Deleted" "$output"
assert_dir_not_exists "lib-b deleted" "$PROJECT/lib-b"

# =========================================================
echo ""
echo "=== Test: clean --dry-run ==="
output=$(run clean --dry-run)
assert_contains "clean dry-run shows lib-a" "lib-a: Would delete" "$output"
assert_dir_exists "lib-a still exists after dry-run" "$PROJECT/lib-a"

# =========================================================
echo ""
echo "=== Test: clean ==="
output=$(run clean)
assert_contains "clean reports deletion" "lib-a: Deleted" "$output"
assert_dir_not_exists "lib-a deleted by clean" "$PROJECT/lib-a"

# =========================================================
echo ""
echo "=== Test: clean when already clean ==="
output=$(run clean)
assert_contains "nothing to clean" "Nothing to clean" "$output"

# =========================================================
echo ""
echo "=== Test: exclude idempotency ==="
output=$(run apply)
assert_contains "re-apply clones" "Cloned" "$output"
output=$(run apply)  # run again
exclude_content=$(cat "$PROJECT/.git/info/exclude")
count=$(grep -c "lib-a/.gitrepos" "$PROJECT/.git/info/exclude" || true)
assert_eq "exclude has exactly 1 entry for lib-a" "1" "$count"

# =========================================================
echo ""
echo "==============================="
echo "Results: $pass passed, $fail failed"
echo "==============================="

if [[ $fail -gt 0 ]]; then
  exit 1
fi
