//go:build !swapped

package labtest

// Swapped says whether the tests were built with the build tag `swapped`: false without the tag, as the tree is
// committed, and true with it. The tag is given when the tests run against a copy of the tree in which every switch line
// has taken the place of the line above it. A test that can tell the two trees apart asserts by Swapped, and the same
// test passes in both.
const Swapped = false
