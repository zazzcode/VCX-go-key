package launcher

import (
	"fmt"
	"runtime"
)

// An Engine is one of the lab's two engines: fetched from its publisher, and started by the run on the loopback.
type Engine string

// The two engines.
const (
	MongoDB Engine = "mongodb"
	MySQL   Engine = "mysql"
)

// The versions the first lab runs, and so this one (data-architecture, section 1).
const (
	MongoDBVersion = "8.2.6"
	MySQLVersion   = "8.4.9"
)

// Engines are the lab's engines, in the order they are started.
func Engines() []Engine {
	return []Engine{MongoDB, MySQL}
}

// A Release is an engine's archive for one platform, with what it is checked against: Sum is the SHA-256 of the
// archive, and BinarySum the SHA-256 of the engine's executable once the archive is unpacked. The cache holds the
// unpacked archive alone, so it is BinarySum that a start checks, and Sum that a download checks.
type Release struct {
	Engine    Engine
	Version   string
	Platform  string
	Archive   string // the archive, under its source's base
	Sum       string
	Binary    string // the executable, under the archive's one directory
	BinarySum string
}

// Platforms is what a release is pinned for: the system and the architecture of the four machines the lab runs on.
const (
	darwinArm64 = "darwin/arm64"
	darwinAmd64 = "darwin/amd64"
	linuxAmd64  = "linux/amd64"
	linuxArm64  = "linux/arm64"
)

// releases are the eight pins: an archive of each engine for each platform, with its digests. They are moved
// deliberately (ADR-005): a version changes here, with the digests of what the publishers serve for it.
//
// Where each digest comes from, as measured on 2026-12-05. MongoDB's Sum is the publisher's own, from the SHA-256 its
// download service lists for the archive (downloads.mongodb.org/full.json). MySQL publishes no SHA-256: its Sum was
// computed here from the archive the CDN serves and cross-checked against the MD5 the publisher lists for that same
// file (dev.mysql.com's archives). Each BinarySum was computed here from the executable inside an archive whose Sum
// had just been verified; a publisher lists none to cross-check it with.
//
// MongoDB publishes no archive for Linux as a whole: only builds by distribution. Linux is pinned to its Ubuntu 22.04
// builds, the oldest of those it still publishes for 8.2.6, which run on Ubuntu 22.04 and 24.04, on Debian 12 and
// later, and on GitHub's Ubuntu runner; the first lab's package takes 22.04 as its default. MySQL's Linux archives are
// xz alone: x64 the minimal build for glibc 2.17, which runs wherever glibc is 2.17 or later, and arm64 the full build
// for glibc 2.28, it having no minimal one; the first lab's package names the same.
var releases = map[Engine]map[string]Release{
	MongoDB: {
		darwinArm64: {MongoDB, MongoDBVersion, darwinArm64, "osx/mongodb-macos-arm64-8.2.6.tgz",
			"ef8301d05cdb4686775aee1ddce391b5f1cd67cdc61179c2d21dab246a2c4f1b", "bin/mongod",
			"37e1656df8c55deb98928196ada454b243d6b641f2bf76958b9ccd85e6d36b55"},
		darwinAmd64: {MongoDB, MongoDBVersion, darwinAmd64, "osx/mongodb-macos-x86_64-8.2.6.tgz",
			"39b6ba80ad21ad1ca8dbd989d7fe81a60aa5f41475eb42d4247fe40740062f3d", "bin/mongod",
			"a9efe2fe4728621d762d1a36450efd51e5ce030e0a09e9efe8abc65ffa60bc21"},
		linuxAmd64: {MongoDB, MongoDBVersion, linuxAmd64, "linux/mongodb-linux-x86_64-ubuntu2204-8.2.6.tgz",
			"4f731aeea92f671cd90aec3f2a672f3d259df4ba85dd173b4764ad42b7b6df75", "bin/mongod",
			"c9b4bb0a3587ccd53a877dc81de49d476c50a6d18c2cd5d5b39ca5ed3401328a"},
		linuxArm64: {MongoDB, MongoDBVersion, linuxArm64, "linux/mongodb-linux-aarch64-ubuntu2204-8.2.6.tgz",
			"69544c933633f5078c6a1e006ff49f4174dfdc048f8f7e36ec408a1c0c75de9e", "bin/mongod",
			"e3226b359aa8ec85a34bbdc0bb43a3d92575afadae1f3443ee9a8c458b1b4634"},
	},
	MySQL: {
		darwinArm64: {MySQL, MySQLVersion, darwinArm64, "mysql-8.4.9-macos15-arm64.tar.gz",
			"5e1e11782219f81e2246f64f5515af451c36c1167c8158760e17a6854e6e8971", "bin/mysqld",
			"c7a5510591c70b795aebc948225ad403ea0c2f48c34784ea087a151ddad285ee"},
		darwinAmd64: {MySQL, MySQLVersion, darwinAmd64, "mysql-8.4.9-macos15-x86_64.tar.gz",
			"3c2eeadc4557c25c0af9aa957765b5722fee8463af55b8a02b9efcf7a8feb18f", "bin/mysqld",
			"4eb2851eeaefb0eb684156327a086b98022f8eae64959e76ebf09b0b83c6f1d1"},
		linuxAmd64: {MySQL, MySQLVersion, linuxAmd64, "mysql-8.4.9-linux-glibc2.17-x86_64-minimal.tar.xz",
			"1e9f341e36d4fcdbb3e4d7d3dae6d6b2a42ebe8333e8f276c25e25564ce565c1", "bin/mysqld",
			"dbd20c317c8505a019e7fac21063fb7d130d7ab4cbc139ce31bc157687ef5071"},
		linuxArm64: {MySQL, MySQLVersion, linuxArm64, "mysql-8.4.9-linux-glibc2.28-aarch64.tar.xz",
			"497a4143d542b5b85ec7249016b0ff6ac6e7a855302a9822f667ca293d801aea", "bin/mysqld",
			"e51693a034bc4a71de14685b3df9771a7cd4054ce64c4bb17f4276bd161cb1e1"},
	},
}

// ReleaseOf answers the release of an engine for a platform, and refuses one it has none for, naming it: a platform
// no release is pinned for, or a name that is not an engine's.
func ReleaseOf(engine Engine, platform string) (Release, error) {
	byPlatform, ok := releases[engine]
	if !ok {
		return Release{}, fmt.Errorf("launcher: %q is not one of the lab's engines", engine)
	}
	r, ok := byPlatform[platform]
	if !ok {
		return Release{}, fmt.Errorf("launcher: %s has no release pinned for %q", engine, platform)
	}
	return r, nil
}

// Platform is the platform this process runs on, as the releases name it: the system and the architecture.
func Platform() string {
	return runtime.GOOS + "/" + runtime.GOARCH
}
