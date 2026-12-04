package main

import (
	"errors"
	"fmt"
	"io/fs"
	"math/rand"
	"os"
	"path"
	"path/filepath"
	"strings"
	"syscall"
)

// The std/path corpus: Go's path package on the inputs of its own tests
// (path/path_test.go: cleantests, splittests, jointests, exttests,
// basetests, dirtests, isAbsTests, and path/match_test.go: matchTests) and
// on seeded random paths, against path's clean, split, join, ext, base,
// dir, is_abs and match. Go's path tests are Copyright 2009 The Go
// Authors, BSD-style license.
//
// Xo's join takes two elements (Go's is variadic), so Go's zero and one
// element join cases are not here.

// pathLegacyInputs are the distinct inputs of the corpus this replaced,
// std/native/path_test.xo: its Go table literals and its seeded random
// paths. Its generator was never in the repository, so the inputs are kept
// here and the corpus stays a superset of it.
var pathLegacyInputs = []string{
	"",
	".",
	"..",
	"....",
	"......xba.b",
	"....gz",
	".../a//./",
	"...a///./",
	"...gz.gz",
	"...gza/./",
	"...x/...x..",
	"...x///.xabc",
	"../",
	"../..",
	"../...",
	"../../",
	"../../abc",
	"../../def",
	"../../mno",
	".././",
	".././/a.babc.x",
	".././a.b.gz",
	"..//.//a.b",
	"..///./",
	"../a.b",
	"../\u00e9abc//",
	"..a.ba",
	"..a.xx.//",
	"..abaa.b",
	"..abc.abc.x",
	"..abc/",
	"..abc//",
	"..b..\u00e9",
	"..b/",
	"..b/./.x/.x",
	"..b/.x",
	"..babc/",
	"..gz.\u00e9",
	"..gzbx./..",
	"..x././",
	"..x/",
	"..\u00e9",
	"./",
	"././",
	"././.gzabc.",
	"././a.b",
	"././a.b/./",
	".//",
	".//.",
	".//b",
	"./abc/",
	"./x.",
	".a.b",
	".a/.gz/",
	".aa.ba",
	".b",
	".go",
	".gz",
	".gz..//abc//.gz",
	".gz..a.baa.b",
	".gz.a.b",
	".gz.b",
	".gz.gz.x.x",
	".gz.gzb/.//",
	".gz.x",
	".gz.x.",
	".gz.x.x./",
	".gz.xx.abc.gz",
	".gz.\u00e9",
	".gz/",
	".gz/.///a/",
	".gz//./\u00e9",
	".gz//a",
	".gz/a.gz.gz",
	".gza.b",
	".gza.b..b",
	".gza.\u00e9a",
	".gza/./a",
	".gzabc..gz.gz",
	".gzabc\u00e9///./",
	".gzabc\u00e9a.b",
	".gzb//",
	".gzba/",
	".gzbabc../",
	".gzbabc.xa.b",
	".gzbb.xa",
	".x",
	".x.",
	".x...",
	".x../a.bb",
	".x..a",
	".x..\u00e9..babc",
	".x././..",
	".x.gzabc",
	".x.gzx.\u00e9x..gz",
	".x.xaa\u00e9.",
	".x.x\u00e9//",
	".x/",
	".x/.",
	".x/./",
	".x/./..a.b\u00e9",
	".x/.//.///.gz\u00e9",
	".x/.gzbx././",
	".x//",
	".x//b",
	".x//b./",
	".x//bb",
	".x/\u00e9",
	".xa.bx.",
	".xa.gz//",
	".xa.gza//",
	".xaa.bb",
	".xabc",
	".xabc..///a",
	".xbabca.b\u00e9x.",
	".xx.",
	".x\u00e9a",
	".\u00e9",
	".\u00e9a/..x.",
	".\u00e9ax.",
	"/",
	"/.",
	"/..",
	"/..../",
	"/.././",
	"/..//..",
	"/..a.b.x.gzx.",
	"/..abcabc",
	"/./",
	"/./..",
	"/./..x",
	"/././/",
	"/././abc",
	"/./.a.b/x./",
	"/./.gza.\u00e9",
	"/./.gzbabc",
	"/./.x.//.x/./",
	"/.//",
	"/.//./",
	"/.//./a.b//b..",
	"/.//./a.b/x.",
	"/.//./\u00e9/./",
	"/.//.x....\u00e9",
	"/.///",
	"/.///a.b",
	"/.///x.a.babcabc",
	"/.//abc.gz",
	"/./a.b",
	"/./a.b.x",
	"/./a.gz",
	"/./abc",
	"/./abc.x..gza",
	"/./abc/def",
	"/./abcb",
	"/./x.",
	"/./x..//.x",
	"/./x./.a.gz",
	"/./\u00e9",
	"/./\u00e9.../",
	"/./\u00e9b",
	"/.gz.xx.\u00e9",
	"/.gz/..\u00e9",
	"/.gza.b",
	"/.x.gz///",
	"/.\u00e9..abc",
	"//",
	"//../b\u00e9",
	"//..\u00e9a.b.",
	"//./",
	"//./.xbb",
	"//./a.ba.b.x",
	"//./aabc",
	"//./x././//",
	"//.gz",
	"//.gz.x",
	"//.gz/",
	"//.x",
	"//.\u00e9",
	"//.\u00e9/b",
	"///",
	"///./.",
	"///./.abcax.",
	"///.//",
	"///.////",
	"////",
	"////.//x.",
	"/////a.b.x",
	"////a.b/x.x.",
	"///a/",
	"///aa",
	"///abc",
	"//a",
	"//a.b.gz",
	"//a.b/./.gz.abc",
	"//a.bab",
	"//a/",
	"//aa.bba.b",
	"//abc",
	"//abc//",
	"//abc///",
	"//b..abc",
	"//b//",
	"//b//a.b",
	"//bb/.",
	"//x.",
	"//x...a",
	"//x.././a",
	"//x..gz.x",
	"//x.//",
	"//x.x.//",
	"//\u00e9",
	"//\u00e9..///",
	"//\u00e9//a.\u00e9",
	"/a",
	"/a..",
	"/a.b././",
	"/a.b.gz.gz\u00e9/",
	"/a.b.x\u00e9b/",
	"/a/../bb",
	"/a/./",
	"/aa.b",
	"/aa.b...x/",
	"/ababca.x",
	"/abc",
	"/abc..x",
	"/abc/",
	"/abc/./bx.a.b",
	"/abc//.gz.x",
	"/abc/def",
	"/abc/def/../..",
	"/abc/def/../../..",
	"/abcabc/.x",
	"/abcabc\u00e9\u00e9b",
	"/ax.x.abc",
	"/b",
	"/b.gzabc",
	"/b.x.x.",
	"/b//././..",
	"/ba",
	"/ba/.///\u00e9",
	"/bx.abc//abc",
	"/foo",
	"/usr/bin/gcc",
	"/x.",
	"/x..../a",
	"/x./////",
	"/x./ba.b.gz",
	"/x.b/",
	"/x.x...abc",
	"/x.\u00e9.gz.x",
	"/\u00e9..",
	"/\u00e9.gz",
	"/\u00e9.x.x",
	"/\u00e9/",
	"/\u00e9b",
	"/\u00e9bx.",
	"/\u00e9x...\u00e9a.b",
	"Base(%q) = %q, want %q",
	"Clean(%q) = %q, want %q",
	"Clean(%q): %v allocs, want zero",
	"Dir(%q) = %q, want %q",
	"Ext(%q) = %q, want %q",
	"IsAbs(%q) = %v, want %v",
	"Join(%q) = %q, want %q",
	"Split(%q) = %q, %q, want %q, %q",
	"a",
	"a..//.gza.b",
	"a..//.x//",
	"a..a.x//",
	"a..abc//",
	"a.ax.",
	"a.b",
	"a.b..",
	"a.b..././/.//./",
	"a.b...gz//a\u00e9",
	"a.b..abc.gz",
	"a.b.abc",
	"a.b.gz",
	"a.b.gz.gz..abca.b",
	"a.b.x.x",
	"a.b/",
	"a.b/./",
	"a.b/./.gzabc\u00e9a",
	"a.b/.//./b.",
	"a.b/.///",
	"a.b//.x..",
	"a.b////\u00e9/./",
	"a.b//abc",
	"a.b//x.abc",
	"a.b/a/",
	"a.b/abcx./",
	"a.ba",
	"a.ba.bx.//a.b",
	"a.ba.gzb",
	"a.ba.x\u00e9.",
	"a.bab",
	"a.babcabcb",
	"a.bb\u00e9",
	"a.dir/",
	"a.dir/b",
	"a.dir/b.go",
	"a.gz",
	"a.x.gz/",
	"a.x//./\u00e9.x",
	"a/",
	"a/./bb",
	"a//",
	"a////.//\u00e9",
	"a//abc/",
	"a//b\u00e9aa.b",
	"a/b",
	"a/b/",
	"a/b/.x",
	"a/b/c",
	"a/b/c.",
	"a/b/c.x",
	"a/b/c/",
	"aa.b/.///abc",
	"aa.b/x.a",
	"aa.x",
	"aa/",
	"aaa.ba.bbabc",
	"aabc",
	"ab",
	"ab.aabc",
	"ab/./.x",
	"abc",
	"abc..a.bb/",
	"abc..abc",
	"abc..\u00e9abc/./",
	"abc./",
	"abc././.x",
	"abc.b",
	"abc.gz",
	"abc.gz/./",
	"abc.x.",
	"abc.x/./",
	"abc.x//./",
	"abc.x/abc/",
	"abc/",
	"abc/.",
	"abc/../../././../def",
	"abc/./../a.b",
	"abc/./../def",
	"abc/./def",
	"abc/.x.x/.gz",
	"abc//",
	"abc//./../def",
	"abc////",
	"abc////def",
	"abc//a.ba.b.gz\u00e9",
	"abc//a.bax.x.",
	"abc//def//ghi",
	"abc/def",
	"abc/def/",
	"abc/def/..",
	"abc/def/../..",
	"abc/def/../../..",
	"abc/def/../../../ghi/jkl/../../../mno",
	"abc/def/../ghi/../jkl",
	"abc/def/ghi",
	"abc/def/ghi/../jkl",
	"abc/def/jkl",
	"abc/jkl",
	"abca.b..babc\u00e9",
	"abca.b/a.b.gz\u00e9",
	"abca.ba.gz",
	"abca.bb///..",
	"abcaax.",
	"abcabc",
	"abcabc/a.ba.b",
	"abcb////",
	"abcx.//",
	"abcx.a",
	"abcx.x..x/.gz",
	"abc\u00e9/a.b",
	"abc\u00e9aabcx.a",
	"ax.",
	"ax./a.x//",
	"a\u00e9abc.",
	"a\u00e9b/.////./",
	"b",
	"b..",
	"b....b/",
	"b.gz",
	"b.gzb",
	"b.x",
	"b.x./",
	"b.x/a.ba.b/./",
	"b/",
	"b/.gz..x",
	"b/.gzax.b",
	"b///.gz",
	"b///.gz.gz",
	"b///abcabc/",
	"ba",
	"ba.b",
	"ba.b.../",
	"ba.b.gz../abc",
	"ba.b\u00e9a.b.gz/",
	"ba/",
	"ba/.././/",
	"ba/./.x\u00e9",
	"baaa.b.x",
	"babc/./",
	"babc\u00e9abc",
	"bb.gz//",
	"bbaa.b",
	"bx.abca.ba",
	"bx.b",
	"c.",
	"c.x",
	"def",
	"four",
	"lala",
	"one",
	"path",
	"path.go",
	"path.pb.go",
	"runtime",
	"skipping AllocsPerRun checks; GOMAXPROCS>1",
	"skipping malloc count in short mode",
	"testing",
	"three",
	"two",
	"x",
	"x.",
	"x...",
	"x.....",
	"x..ax././/",
	"x..gz",
	"x..gzabcx.",
	"x./.",
	"x././",
	"x././/./.x",
	"x.//",
	"x.///a../",
	"x./a\u00e9",
	"x.a",
	"x.a.b/./\u00e9",
	"x.a.ba/",
	"x.a.bb..//",
	"x.a.bb/",
	"x.a/\u00e9",
	"x.aaa.b//abc",
	"x.abc//a.b",
	"x.abcb.",
	"x.x.",
	"x.x.bx.\u00e9\u00e9",
	"x.\u00e9",
	"x.\u00e9/.//",
	"x.\u00e9/./a.b\u00e9a",
	"x.\u00e9a.b.gz/.//",
	"x/",
	"\u00e9",
	"\u00e9.",
	"\u00e9....x//b",
	"\u00e9./..gzb",
	"\u00e9.a.b/.///\u00e9",
	"\u00e9.abc/./",
	"\u00e9.gz///",
	"\u00e9.gza...x",
	"\u00e9.gzbabc",
	"\u00e9.x//.x",
	"\u00e9.xa.ba//",
	"\u00e9/",
	"\u00e9/.",
	"\u00e9/...x",
	"\u00e9/./.gza.babc",
	"\u00e9/.///a/.x",
	"\u00e9////./",
	"\u00e9/a.b",
	"\u00e9/b",
	"\u00e9/\u00e9",
	"\u00e9/\u00e9/.//./",
	"\u00e9a..",
	"\u00e9a.b.x.bb",
	"\u00e9a.b/.//.//",
	"\u00e9a//x.//./",
	"\u00e9aa.xa.b",
	"\u00e9abc",
	"\u00e9abc.b",
	"\u00e9abc\u00e9",
	"\u00e9b.x/./",
	"\u00e9b/",
	"\u00e9b//",
	"\u00e9x.",
	"\u00e9x././\u00e9.gz/./",
}

// pathLegacyJoins are that corpus's join pairs.
var pathLegacyJoins = [][2]string{
	{"", ""},
	{"", ".."},
	{"", "....gz"},
	{"", "../.."},
	{"", "../../"},
	{"", "../../abc"},
	{"", ".././"},
	{"", "..b..\u00e9"},
	{"", "..b/"},
	{"", "..b/.x"},
	{"", "..gzbx./.."},
	{"", "././"},
	{"", "./x."},
	{"", ".gz"},
	{"", ".gz..a.baa.b"},
	{"", ".gz.xx.abc.gz"},
	{"", ".gz/.///a/"},
	{"", ".gza.b"},
	{"", ".gzabc..gz.gz"},
	{"", ".gzabc\u00e9///./"},
	{"", ".x"},
	{"", ".x."},
	{"", ".x..."},
	{"", ".x/./"},
	{"", ".x//bb"},
	{"", ".xx."},
	{"", "/"},
	{"", "/."},
	{"", "/..a.b.x.gzx."},
	{"", "/./"},
	{"", "/./..x"},
	{"", "/./.a.b/x./"},
	{"", "/.///"},
	{"", "/.///x.a.babcabc"},
	{"", "/./abcb"},
	{"", "/.gz/..\u00e9"},
	{"", "/.\u00e9..abc"},
	{"", "//"},
	{"", "//.x"},
	{"", "///./."},
	{"", "///.////"},
	{"", "////"},
	{"", "////.//x."},
	{"", "///aa"},
	{"", "//b//a.b"},
	{"", "//x.././a"},
	{"", "//x.//"},
	{"", "/a"},
	{"", "/a.b.gz.gz\u00e9/"},
	{"", "/abc/./bx.a.b"},
	{"", "/ax.x.abc"},
	{"", "/x."},
	{"", "/x.x...abc"},
	{"", "/\u00e9.x.x"},
	{"", "Clean(%q) = %q, want %q"},
	{"", "a.b"},
	{"", "a.b.gz"},
	{"", "a.b//x.abc"},
	{"", "a.ba"},
	{"", "a.ba.x\u00e9."},
	{"", "a//"},
	{"", "a//b\u00e9aa.b"},
	{"", "a/b/.x"},
	{"", "a/b/c."},
	{"", "a/b/c/"},
	{"", "aa.b/.///abc"},
	{"", "ab"},
	{"", "abc"},
	{"", "abc././.x"},
	{"", "abc.gz/./"},
	{"", "abc/def/../.."},
	{"", "abc/def/../../../ghi/jkl/../../../mno"},
	{"", "abc/def/../ghi/../jkl"},
	{"", "abca.b/a.b.gz\u00e9"},
	{"", "abcx.x..x/.gz"},
	{"", "abc\u00e9/a.b"},
	{"", "ax."},
	{"", "a\u00e9b/.////./"},
	{"", "b"},
	{"", "baaa.b.x"},
	{"", "babc/./"},
	{"", "bb.gz//"},
	{"", "bx.abca.ba"},
	{"", "four"},
	{"", "one"},
	{"", "x..gz"},
	{"", "x.a.ba/"},
	{"", "x.aaa.b//abc"},
	{"", "\u00e9"},
	{"", "\u00e9.abc/./"},
	{"", "\u00e9.gza...x"},
	{"", "\u00e9/b"},
	{".", ""},
	{".", "...x/...x.."},
	{".", "..a.xx.//"},
	{".", "..b/./.x/.x"},
	{".", "..babc/"},
	{".", ".x.x\u00e9//"},
	{".", "/./a.b"},
	{".", "a.b//.x.."},
	{".", "b/"},
	{"..", "...."},
	{"..", "..a.xx.//"},
	{"..", ".gz/"},
	{"..", "//"},
	{"..", "//.x"},
	{"..", "b/.gz..x"},
	{"..", "x.a/\u00e9"},
	{"....", "a.b..abc.gz"},
	{"....", "abcx.a"},
	{"......xba.b", ".gzbabc.xa.b"},
	{".../a//./", "."},
	{".../a//./", "/"},
	{".../a//./", "/b"},
	{"...a///./", "./x."},
	{"...a///./", "\u00e9/\u00e9/.//./"},
	{"...gz.gz", ".gzba/"},
	{"...gz.gz", "\u00e9b//"},
	{"...gza/./", ".x"},
	{"...x/...x..", ""},
	{"...x/...x..", "/./\u00e9.../"},
	{"...x/...x..", "abc/def/../../../ghi/jkl/../../../mno"},
	{"...x///.xabc", "a\u00e9abc."},
	{"../", "."},
	{"../", "\u00e9/.///a/.x"},
	{"../", "\u00e9/\u00e9"},
	{"../", "\u00e9a.b/.//.//"},
	{"../..", "ab"},
	{"../../", ""},
	{"../../abc", ".x/.gzbx././"},
	{"../../abc", "/./.gzbabc"},
	{"../../def", "/./..x"},
	{"../../mno", "...a///./"},
	{".././", "abc"},
	{".././/a.babc.x", "abc/def/../ghi/../jkl"},
	{".././a.b.gz", "/.//.x....\u00e9"},
	{".././a.b.gz", "abc"},
	{"..//.//a.b", ".gza.b"},
	{"..///./", "//a.b/./.gz.abc"},
	{"..///./", "abc/def/../.."},
	{"../a.b", "/..//.."},
	{"../a.b", "/./..x"},
	{"../\u00e9abc//", ".b"},
	{"../\u00e9abc//", ".x.x\u00e9//"},
	{"..a.ba", ".x/./..a.b\u00e9"},
	{"..abc.abc.x", ".x/."},
	{"..abc.abc.x", "a/b/c/"},
	{"..abc.abc.x", "abc.x//./"},
	{"..abc.abc.x", "b"},
	{"..abc/", ".x.gzabc"},
	{"..abc//", "babc\u00e9abc"},
	{"..b..\u00e9", "/a/./"},
	{"..b..\u00e9", "abc..abc"},
	{"..b/./.x/.x", ".x\u00e9a"},
	{"..b/./.x/.x", "\u00e9a//x.//./"},
	{"..b/.x", "x.x."},
	{"..babc/", "a"},
	{"..x././", "\u00e9/.///a/.x"},
	{"..x/", ""},
	{"..x/", "../.."},
	{"..x/", "abc/./../def"},
	{"..x/", "abc/def/../../.."},
	{"./", "a.b/"},
	{"././", ".x..."},
	{"././", "a"},
	{"././a.b", ".gz.x.x./"},
	{".//", "..a.xx.//"},
	{".//", ".x/./"},
	{".//.", ".gzabc..gz.gz"},
	{".//.", ".xabc"},
	{".//.", "x."},
	{"./x.", "a.x//./\u00e9.x"},
	{"./x.", "abc.x//./"},
	{".a.b", ""},
	{".a.b", "b/.gz..x"},
	{".a/.gz/", "/"},
	{".a/.gz/", "/b"},
	{".aa.ba", ".x.gzabc"},
	{".b", "a.b/abcx./"},
	{".b", "x./a\u00e9"},
	{".go", ""},
	{".go", "x.x."},
	{".go", "\u00e9.abc/./"},
	{".gz", "."},
	{".gz", ".gz"},
	{".gz", ".x"},
	{".gz", ".xa.gza//"},
	{".gz", "/./"},
	{".gz", "//a.bab"},
	{".gz", "/\u00e9bx."},
	{".gz", "a.b//abc"},
	{".gz", "a//abc/"},
	{".gz", "a/b/.x"},
	{".gz", "abc.x//./"},
	{".gz", "a\u00e9abc."},
	{".gz", "b"},
	{".gz", "three"},
	{".gz", "x.\u00e9/./a.b\u00e9a"},
	{".gz..//abc//.gz", ""},
	{".gz..//abc//.gz", "/.."},
	{".gz..//abc//.gz", "/..a.b.x.gzx."},
	{".gz..a.baa.b", "//b..abc"},
	{".gz..a.baa.b", "b/.gzax.b"},
	{".gz.a.b", ""},
	{".gz.a.b", "a.b"},
	{".gz.a.b", "abc..abc"},
	{".gz.a.b", "b/"},
	{".gz.b", "abc//def//ghi"},
	{".gz.gzb/.//", ".x"},
	{".gz.gzb/.//", "a/"},
	{".gz.x", ".x../a.bb"},
	{".gz.x", "babc\u00e9abc"},
	{".gz.x.", "/"},
	{".gz.x.x./", "//"},
	{".gz.\u00e9", "....gz"},
	{".gz/", "//.\u00e9"},
	{".gz/", "abc"},
	{".gz/", "abc/def/"},
	{".gz/", "\u00e9////./"},
	{".gz/.///a/", "abc/def/ghi/../jkl"},
	{".gz/a.gz.gz", "a.ax."},
	{".gza.b", ""},
	{".gza.b", "\u00e9."},
	{".gza.b..b", ""},
	{".gza.b..b", "././"},
	{".gza.\u00e9a", ""},
	{".gza/./a", "b"},
	{".gza/./a", "b/"},
	{".gzabc..gz.gz", "x.//"},
	{".gzabc\u00e9///./", "x.abcb."},
	{".gzabc\u00e9a.b", ""},
	{".gzabc\u00e9a.b", "/.///"},
	{".gzba/", ""},
	{".gzba/", ".."},
	{".gzbabc../", "//"},
	{".gzbabc../", "/b.gzabc"},
	{".gzbabc.xa.b", "\u00e9abc"},
	{".gzbb.xa", "//./aabc"},
	{".gzbb.xa", "a.b/"},
	{".x", ""},
	{".x", "."},
	{".x", "..abc.abc.x"},
	{".x", "./"},
	{".x", "././a.b"},
	{".x", "//abc"},
	{".x", "abc"},
	{".x", "abc//def//ghi"},
	{".x", "abcabc"},
	{".x", "bx.abca.ba"},
	{".x...", "/./abc.x..gza"},
	{".x...", "//./a.ba.b.x"},
	{".x..a", "path.go"},
	{".x..\u00e9..babc", "/./.gzbabc"},
	{".x././..", ".gza/./a"},
	{".x.gzabc", "/./"},
	{".x.gzx.\u00e9x..gz", "././"},
	{".x.xaa\u00e9.", "///aa"},
	{".x.x\u00e9//", "//"},
	{".x/", "..x././"},
	{".x/", "x.aaa.b//abc"},
	{".x/.", "."},
	{".x/.", "//"},
	{".x/.", "x..gzabcx."},
	{".x/./", "/./abc"},
	{".x/.//.///.gz\u00e9", ""},
	{".x/.//.///.gz\u00e9", "\u00e9"},
	{".x/.gzbx././", "..//.//a.b"},
	{".x/.gzbx././", "bx.abca.ba"},
	{".x//", "a.b"},
	{".x//", "a/b/c."},
	{".x//b./", "/.gza.b"},
	{".x//b./", "Clean(%q) = %q, want %q"},
	{".x//b./", "babc\u00e9abc"},
	{".x//bb", "/"},
	{".x//bb", "a.b.x.x"},
	{".x//bb", "a/b"},
	{".x/\u00e9", ".x//"},
	{".xabc", "/aa.b...x/"},
	{".xabc", "ba"},
	{".xabc..///a", "..a.ba"},
	{".xabc..///a", "//\u00e9..///"},
	{".xabc..///a", "/a.b.x\u00e9b/"},
	{".xabc..///a", "abca.ba.gz"},
	{".xx.", "."},
	{".x\u00e9a", ".gzbb.xa"},
	{".\u00e9", ".gz"},
	{".\u00e9", "///"},
	{".\u00e9ax.", "/.//abc.gz"},
	{".\u00e9ax.", "b.."},
	{".\u00e9ax.", "b///abcabc/"},
	{"/", "..babc/"},
	{"/", "./abc/"},
	{"/", ".gz"},
	{"/", ".gz.a.b"},
	{"/", "/.//"},
	{"/", "//x..gz.x"},
	{"/", "Ext(%q) = %q, want %q"},
	{"/", "abc"},
	{"/", "abcx.a"},
	{"/", "a\u00e9abc."},
	{"/", "c."},
	{"/", "x/"},
	{"/", "\u00e9/...x"},
	{"/.", "..x././"},
	{"/.", "/ba"},
	{"/..", "..abc//"},
	{"/..", ".x"},
	{"/..../", ""},
	{"/..../", "x."},
	{"/.././", "Ext(%q) = %q, want %q"},
	{"/.././", "x....."},
	{"/..//..", ".gz"},
	{"/..a.b.x.gzx.", ".gzba/"},
	{"/./", "..a.xx.//"},
	{"/./", ".gz"},
	{"/./", ".gz/"},
	{"/./", ".x.x\u00e9//"},
	{"/./", "/ax.x.abc"},
	{"/./", "a.dir/b.go"},
	{"/./", "a/b/.x"},
	{"/./", "aa.x"},
	{"/./", "aabc"},
	{"/./", "abc.x//./"},
	{"/./", "abc/def/.."},
	{"/./", "ax./a.x//"},
	{"/./", "b/"},
	{"/./", "\u00e9b.x/./"},
	{"/./..", ".xbabca.b\u00e9x."},
	{"/./..", "/"},
	{"/./..", "\u00e9aa.xa.b"},
	{"/./..x", "/x.b/"},
	{"/././/", ""},
	{"/./.a.b/x./", "/bx.abc//abc"},
	{"/./.gzbabc", ""},
	{"/./.x.//.x/./", ""},
	{"/.//", "//./aabc"},
	{"/.//./", ".."},
	{"/.//./", "Base(%q) = %q, want %q"},
	{"/.//./a.b/x.", "a.b..././/.//./"},
	{"/.//./\u00e9/./", "..//.//a.b"},
	{"/.//./\u00e9/./", "..x././"},
	{"/.///", "b///abcabc/"},
	{"/.///a.b", ".gz"},
	{"/.//abc.gz", ".gz.gzb/.//"},
	{"/.//abc.gz", ".x"},
	{"/.//abc.gz", "a.b//x.abc"},
	{"/./a.b.x", "//x.//"},
	{"/./a.b.x", "x.aaa.b//abc"},
	{"/./a.gz", ""},
	{"/./a.gz", "/./"},
	{"/./abc.x..gza", "."},
	{"/./abc.x..gza", ".gz.gz.x.x"},
	{"/./abc.x..gza", "/usr/bin/gcc"},
	{"/./abc.x..gza", "abc.gz/./"},
	{"/./abc/def", "/./"},
	{"/./abc/def", "abc/jkl"},
	{"/./x.", ".xa.gz//"},
	{"/./x./.a.gz", "x.aaa.b//abc"},
	{"/./\u00e9", "///.////"},
	{"/./\u00e9b", "."},
	{"/./\u00e9b", ".x/.//.///.gz\u00e9"},
	{"/./\u00e9b", "a"},
	{"/.gz.xx.\u00e9", ".gzbabc.xa.b"},
	{"/.gz/..\u00e9", ".gzbb.xa"},
	{"/.gza.b", ".gz"},
	{"/.\u00e9..abc", "abc////def"},
	{"//", ""},
	{"//", ".."},
	{"//", ".gza.b"},
	{"//", ".gzba/"},
	{"//", ".x"},
	{"//", "//"},
	{"//", "/ababca.x"},
	{"//", "/x..../a"},
	{"//", "a.ba"},
	{"//", "a/b/"},
	{"//", "abc/"},
	{"//", "abc//./../def"},
	{"//", "x.a/\u00e9"},
	{"//", "\u00e9"},
	{"//", "\u00e9/"},
	{"//..\u00e9a.b.", "aaa.ba.bbabc"},
	{"//./", "abc.gz/./"},
	{"//./", "x."},
	{"//./a.ba.b.x", "/\u00e9/"},
	{"//./aabc", ""},
	{"//./aabc", "a"},
	{"//./x././//", "../../def"},
	{"//.gz.x", ""},
	{"//.gz.x", "ba.b.../"},
	{"//.gz/", ""},
	{"//.gz/", "..a.ba"},
	{"//.x", ".gzb//"},
	{"//.x", "abc/./../def"},
	{"//.x", "\u00e9abc\u00e9"},
	{"//.\u00e9", ""},
	{"//.\u00e9/b", "/.gza.b"},
	{"//.\u00e9/b", "abca.ba.gz"},
	{"///./.abcax.", ".gz.x."},
	{"///./.abcax.", "\u00e9a.."},
	{"///.//", ""},
	{"///.//", "/././abc"},
	{"///.////", ""},
	{"///.////", "//x.//"},
	{"///.////", "/a.."},
	{"////", "x..gz"},
	{"////.//x.", "b/.gzax.b"},
	{"///a/", ".gz.a.b"},
	{"///aa", ".x/./"},
	{"///aa", "abc//def//ghi"},
	{"///abc", ""},
	{"///abc", ".gz//a"},
	{"//a.b.gz", "../a.b"},
	{"//a.b.gz", "x."},
	{"//a.b/./.gz.abc", ""},
	{"//a.b/./.gz.abc", ".gzbabc.xa.b"},
	{"//a.bab", "a.b"},
	{"//aa.bba.b", "b/.gz..x"},
	{"//aa.bba.b", "path.pb.go"},
	{"//abc", ""},
	{"//abc//", "abc/.x.x/.gz"},
	{"//abc///", ""},
	{"//b//", "/.///a.b"},
	{"//b//a.b", "\u00e9/."},
	{"//bb/.", ".x"},
	{"//bb/.", "/abc//.gz.x"},
	{"//x.", "/..../"},
	{"//x.", "//abc///"},
	{"//x...a", "/"},
	{"//x.//", "/./x..//.x"},
	{"//x.//", "/a"},
	{"//x.x.//", ".gz"},
	{"//\u00e9..///", ""},
	{"//\u00e9..///", "..b..\u00e9"},
	{"//\u00e9..///", "abca.b/a.b.gz\u00e9"},
	{"//\u00e9//a.\u00e9", "/"},
	{"//\u00e9//a.\u00e9", "/./.a.b/x./"},
	{"//\u00e9//a.\u00e9", "/./abc"},
	{"/a", "a/b/c"},
	{"/a.b././", "//a/"},
	{"/a.b.gz.gz\u00e9/", "//.\u00e9/b"},
	{"/a.b.x\u00e9b/", ""},
	{"/a.b.x\u00e9b/", "a.b/./.gzabc\u00e9a"},
	{"/a.b.x\u00e9b/", "abcx.x..x/.gz"},
	{"/ababca.x", "."},
	{"/ababca.x", "a\u00e9b/.////./"},
	{"/abc", "/ax.x.abc"},
	{"/abc..x", "/..a.b.x.gzx."},
	{"/abc/./bx.a.b", ""},
	{"/abc/./bx.a.b", "abc.x/abc/"},
	{"/abc/def", "/./.."},
	{"/abc/def/../..", "ab"},
	{"/abc/def/../../..", "/./x./.a.gz"},
	{"/abcabc/.x", "abc.gz"},
	{"/ax.x.abc", "./abc/"},
	{"/ax.x.abc", "b///.gz"},
	{"/b", "a/"},
	{"/b", "abc/."},
	{"/b.x.x.", ""},
	{"/b.x.x.", "/b.gzabc"},
	{"/b.x.x.", "abc..a.bb/"},
	{"/b//././..", ""},
	{"/b//././..", ".x.xaa\u00e9."},
	{"/bx.abc//abc", "/./abc/def"},
	{"/bx.abc//abc", "a.b"},
	{"/foo", ""},
	{"/foo", "a.b"},
	{"/x..../a", ""},
	{"/x..../a", "./"},
	{"/x..../a", "/b"},
	{"/x./////", "abcx.//"},
	{"/x./ba.b.gz", ""},
	{"/x./ba.b.gz", ".gz/"},
	{"/x.b/", ".gzba/"},
	{"/x.b/", ".x"},
	{"/x.x...abc", "a/"},
	{"/x.\u00e9.gz.x", "//"},
	{"/x.\u00e9.gz.x", "aabc"},
	{"/\u00e9..", ".gz/"},
	{"/\u00e9.gz", ""},
	{"/\u00e9b", "/./"},
	{"/\u00e9b", "a.x.gz/"},
	{"/\u00e9x...\u00e9a.b", ".xabc"},
	{"Base(%q) = %q, want %q", "/"},
	{"Base(%q) = %q, want %q", "/.///x.a.babcabc"},
	{"Clean(%q): %v allocs, want zero", "../"},
	{"Clean(%q): %v allocs, want zero", ".gzbabc.xa.b"},
	{"Clean(%q): %v allocs, want zero", ".x/."},
	{"Clean(%q): %v allocs, want zero", "/./"},
	{"Dir(%q) = %q, want %q", ".a/.gz/"},
	{"Dir(%q) = %q, want %q", ".x../a.bb"},
	{"Ext(%q) = %q, want %q", "/b.gzabc"},
	{"Ext(%q) = %q, want %q", "x."},
	{"IsAbs(%q) = %v, want %v", "aaa.ba.bbabc"},
	{"IsAbs(%q) = %v, want %v", "ab/./.x"},
	{"Join(%q) = %q, want %q", ""},
	{"Join(%q) = %q, want %q", ".x/"},
	{"Join(%q) = %q, want %q", "/./"},
	{"Split(%q) = %q, %q, want %q, %q", "b/"},
	{"a", "."},
	{"a", "/./a.b.x"},
	{"a", "Split(%q) = %q, %q, want %q, %q"},
	{"a", "a.ba.gzb"},
	{"a", "abc./"},
	{"a", "x."},
	{"a..//.gza.b", ""},
	{"a..a.x//", ""},
	{"a.ax.", ""},
	{"a.ax.", "."},
	{"a.b", ""},
	{"a.b", ".//"},
	{"a.b", ".gz.xx.abc.gz"},
	{"a.b", ".x"},
	{"a.b", ".x//b./"},
	{"a.b", "///abc"},
	{"a.b", "//abc//"},
	{"a.b", "abc"},
	{"a.b..", "abc.b"},
	{"a.b...gz//a\u00e9", ""},
	{"a.b...gz//a\u00e9", "/"},
	{"a.b/", ""},
	{"a.b/./.gzabc\u00e9a", "a/b"},
	{"a.b/./.gzabc\u00e9a", "abc/def/ghi/../jkl"},
	{"a.b/.//./b.", ".x."},
	{"a.b/.//./b.", "\u00e9abc"},
	{"a.b/.///", ""},
	{"a.b/.///", ".x/.//.///.gz\u00e9"},
	{"a.b/.///", "/."},
	{"a.b//.x..", "/.///"},
	{"a.b//.x..", "a.dir/b"},
	{"a.b//abc", ".xa.gz//"},
	{"a.b//abc", "//"},
	{"a.b//abc", "/a/../bb"},
	{"a.b//abc", "a.b...gz//a\u00e9"},
	{"a.b/a/", "x.a.ba/"},
	{"a.b/a/", "x.x."},
	{"a.b/abcx./", "//..\u00e9a.b."},
	{"a.ba", "\u00e9abc"},
	{"a.ba.gzb", "/bx.abc//abc"},
	{"a.ba.x\u00e9.", ""},
	{"a.bab", "a/b/c."},
	{"a.babcabcb", "/.//"},
	{"a.dir/", "//x...a"},
	{"a.dir/b", "//a"},
	{"a.dir/b", "a.b..abc.gz"},
	{"a.gz", "x./a\u00e9"},
	{"a.x.gz/", ""},
	{"a.x//./\u00e9.x", ""},
	{"a/", "/.x.gz///"},
	{"a/./bb", ""},
	{"a//", "a.b"},
	{"a//", "a.b//.x.."},
	{"a////.//\u00e9", "a/b/c/"},
	{"a////.//\u00e9", "ba/./.x\u00e9"},
	{"a//abc/", ".x/\u00e9"},
	{"a/b", "//"},
	{"a/b/", "\u00e9"},
	{"a/b/.x", "..//.//a.b"},
	{"a/b/.x", "/.///"},
	{"a/b/.x", "a.ba"},
	{"a/b/.x", "abc"},
	{"a/b/c", "\u00e9"},
	{"a/b/c/", "/.gz.xx.\u00e9"},
	{"a/b/c/", "//\u00e9..///"},
	{"a/b/c/", "a/"},
	{"aaa.ba.bbabc", "/./.a.b/x./"},
	{"aabc", ""},
	{"aabc", "a/b/c"},
	{"aabc", "\u00e9.x//.x"},
	{"aabc", "\u00e9a//x.//./"},
	{"ab/./.x", ".x.gzabc"},
	{"ab/./.x", ".x/"},
	{"ab/./.x", "/.///a.b"},
	{"ab/./.x", "Clean(%q): %v allocs, want zero"},
	{"abc", ""},
	{"abc", "./abc/"},
	{"abc", "aabc"},
	{"abc", "\u00e9abc"},
	{"abc..a.bb/", "/abc//.gz.x"},
	{"abc..a.bb/", "abc..a.bb/"},
	{"abc..a.bb/", "path.go"},
	{"abc..\u00e9abc/./", "//\u00e9..///"},
	{"abc./", "/bx.abc//abc"},
	{"abc.b", ""},
	{"abc.b", "a//"},
	{"abc.gz", "."},
	{"abc.gz", "././.gzabc."},
	{"abc.gz", "ab"},
	{"abc.gz/./", "/a.."},
	{"abc.gz/./", "abc/./../def"},
	{"abc.x/./", "a.bb\u00e9"},
	{"abc.x/./", "abc/def/../ghi/../jkl"},
	{"abc.x//./", "abc//"},
	{"abc.x//./", "abcaax."},
	{"abc.x/abc/", ""},
	{"abc.x/abc/", "///.//"},
	{"abc.x/abc/", "//\u00e9..///"},
	{"abc/", ".gz.a.b"},
	{"abc/", "abc/../../././../def"},
	{"abc/../../././../def", "skipping malloc count in short mode"},
	{"abc/./../def", ".//b"},
	{"abc/./def", "aa/"},
	{"abc/.x.x/.gz", ".x.x\u00e9//"},
	{"abc/.x.x/.gz", "//bb/."},
	{"abc//", "/"},
	{"abc//./../def", "//"},
	{"abc////def", ""},
	{"abc////def", "x.\u00e9"},
	{"abc//a.bax.x.", "Ext(%q) = %q, want %q"},
	{"abc//a.bax.x.", "a.b"},
	{"abc/def", "//.x"},
	{"abc/def/", "//../b\u00e9"},
	{"abc/def/..", "a//"},
	{"abc/def/../../../ghi/jkl/../../../mno", "//a.bab"},
	{"abc/def/../../../ghi/jkl/../../../mno", "a.b/.//./b."},
	{"abc/def/../ghi/../jkl", ""},
	{"abc/def/../ghi/../jkl", "././.gzabc."},
	{"abc/def/../ghi/../jkl", "x.x."},
	{"abc/def/jkl", "abc/../../././../def"},
	{"abc/jkl", ".gz.a.b"},
	{"abca.b/a.b.gz\u00e9", ".gz"},
	{"abca.b/a.b.gz\u00e9", "//./.xbb"},
	{"abca.b/a.b.gz\u00e9", "x./a\u00e9"},
	{"abca.ba.gz", ""},
	{"abca.bb///..", "../../def"},
	{"abcabc/a.ba.b", "/ba"},
	{"abcb////", "Clean(%q) = %q, want %q"},
	{"abcx.//", "abcx.x..x/.gz"},
	{"abcx.x..x/.gz", "..b/.x"},
	{"abc\u00e9/a.b", "/./.a.b/x./"},
	{"abc\u00e9aabcx.a", ".x"},
	{"abc\u00e9aabcx.a", "//./.xbb"},
	{"abc\u00e9aabcx.a", "ab"},
	{"ax./a.x//", ".x/."},
	{"a\u00e9abc.", ""},
	{"a\u00e9abc.", ".xa.gza//"},
	{"a\u00e9b/.////./", "ax."},
	{"b", ".gz.gzb/.//"},
	{"b", "/./"},
	{"b", "/.//./a.b//b.."},
	{"b", "//x."},
	{"b", "/abcabc/.x"},
	{"b", "a.b.gz"},
	{"b", "\u00e9.gza...x"},
	{"b..", "a.bb\u00e9"},
	{"b..", "x.a.ba/"},
	{"b....b/", "/ababca.x"},
	{"b.gz", "/./\u00e9b"},
	{"b.gz", "//\u00e9..///"},
	{"b.gz", "x..gzabcx."},
	{"b.gzb", ""},
	{"b.gzb", "a//"},
	{"b.x", ""},
	{"b.x./", "/abc..x"},
	{"b/.gzax.b", "/./.."},
	{"b///.gz.gz", "//b..abc"},
	{"ba", "/./abcb"},
	{"ba.b.../", "\u00e9abc\u00e9"},
	{"ba.b\u00e9a.b.gz/", "../.."},
	{"ba/", "///a/"},
	{"ba/./.x\u00e9", "b/.gzax.b"},
	{"babc\u00e9abc", ".gz..//abc//.gz"},
	{"babc\u00e9abc", ".xa.gz//"},
	{"bb.gz//", ".gz"},
	{"bbaa.b", ""},
	{"bbaa.b", ".."},
	{"bbaa.b", "abcx.x..x/.gz"},
	{"bbaa.b", "b.x"},
	{"bbaa.b", "x.\u00e9/./a.b\u00e9a"},
	{"bx.abca.ba", "a..a.x//"},
	{"bx.abca.ba", "\u00e9a.b/.//.//"},
	{"bx.b", "x.aaa.b//abc"},
	{"c.x", "...x///.xabc"},
	{"c.x", ".x//b"},
	{"c.x", "/ba/.///\u00e9"},
	{"path", "/"},
	{"path.pb.go", ""},
	{"skipping AllocsPerRun checks; GOMAXPROCS>1", "//\u00e9//a.\u00e9"},
	{"skipping AllocsPerRun checks; GOMAXPROCS>1", "abc/def/"},
	{"skipping malloc count in short mode", "...."},
	{"three", "/."},
	{"x", "//x.././a"},
	{"x.", ""},
	{"x.", "babc/./"},
	{"x.", "x.a.ba/"},
	{"x.", "\u00e9/\u00e9"},
	{"x...", ""},
	{"x...", "a.b/.///"},
	{"x...", "a.b////\u00e9/./"},
	{"x...", "abc/./def"},
	{"x..ax././/", ""},
	{"x..ax././/", "a.b..abc.gz"},
	{"x..gz", ""},
	{"x..gz", "\u00e9aa.xa.b"},
	{"x./.", "../"},
	{"x././", ".xa.gza//"},
	{"x././/./.x", "//../b\u00e9"},
	{"x././/./.x", "x.a.ba/"},
	{"x./a\u00e9", "...x/...x.."},
	{"x./a\u00e9", "..abc.abc.x"},
	{"x./a\u00e9", "ax./a.x//"},
	{"x.a", ".gz.b"},
	{"x.a", "//"},
	{"x.a.b/./\u00e9", ""},
	{"x.a.b/./\u00e9", "../../"},
	{"x.a.ba/", "a.b/abcx./"},
	{"x.a.ba/", "a.x.gz/"},
	{"x.a.ba/", "abc"},
	{"x.a.ba/", "abcx.//"},
	{"x.a/\u00e9", "a.ax."},
	{"x.aaa.b//abc", "/"},
	{"x.abcb.", "/.\u00e9..abc"},
	{"x.\u00e9", ""},
	{"x.\u00e9", ".gzabc..gz.gz"},
	{"x.\u00e9/./a.b\u00e9a", "../"},
	{"x.\u00e9/./a.b\u00e9a", "b"},
	{"x.\u00e9a.b.gz/.//", "abc.x//./"},
	{"x/", ""},
	{"\u00e9", "/\u00e9.x.x"},
	{"\u00e9", "abc.gz"},
	{"\u00e9", "\u00e9."},
	{"\u00e9.", "b"},
	{"\u00e9....x//b", ".."},
	{"\u00e9....x//b", "x..gz"},
	{"\u00e9.a.b/.///\u00e9", "//"},
	{"\u00e9.abc/./", "/./"},
	{"\u00e9.gza...x", "a.b"},
	{"\u00e9.x//.x", "path.go"},
	{"\u00e9.xa.ba//", "path.pb.go"},
	{"\u00e9/", "a..//.gza.b"},
	{"\u00e9/.", ""},
	{"\u00e9/...x", "a.b/./.gzabc\u00e9a"},
	{"\u00e9/...x", "x.a"},
	{"\u00e9/.///a/.x", ""},
	{"\u00e9/.///a/.x", ".gz"},
	{"\u00e9/.///a/.x", "/././/"},
	{"\u00e9////./", "/./"},
	{"\u00e9/a.b", "/./"},
	{"\u00e9/a.b", "x././/./.x"},
	{"\u00e9/b", "Clean(%q) = %q, want %q"},
	{"\u00e9/b", "aa.b/x.a"},
	{"\u00e9/\u00e9", ".x/.gzbx././"},
	{"\u00e9/\u00e9/.//./", "abc/def/../ghi/../jkl"},
	{"\u00e9/\u00e9/.//./", "x.x."},
	{"\u00e9a..", "/x.x...abc"},
	{"\u00e9a..", "ab"},
	{"\u00e9a.b.x.bb", "x/"},
	{"\u00e9a.b/.//.//", ""},
	{"\u00e9a.b/.//.//", ".gz..//abc//.gz"},
	{"\u00e9aa.xa.b", "....gz"},
	{"\u00e9b.x/./", ""},
	{"\u00e9b.x/./", ".gz.x.x./"},
	{"\u00e9b.x/./", "/"},
	{"\u00e9b.x/./", "two"},
	{"\u00e9b/", ".gz.gz.x.x"},
	{"\u00e9b/", "/"},
	{"\u00e9x.", "//x.//"},
	{"\u00e9x.", "abc.gz"},
	{"\u00e9x././\u00e9.gz/./", ""},
	{"\u00e9x././\u00e9.gz/./", "/.gz.xx.\u00e9"},
	{"\u00e9x././\u00e9.gz/./", "//b//a.b"},
}

// goSplitPaths are the inputs of Go's splittests (path_test.go).
var goSplitPaths = []string{
	"a/b", "a/b/", "a/", "a", "/",
}

// goIsAbsPaths are the inputs of Go's isAbsTests (path_test.go).
var goIsAbsPaths = []string{
	"", "/", "/usr/bin/gcc", "..", "/a/../bb", ".", "./", "lala",
}

// goMatchCases are Go's matchTests (match_test.go) as (pattern, name); the
// result and any ErrBadPattern come from path.Match itself.
var goMatchCases = [][2]string{
	{"abc", "abc"},
	{"*", "abc"},
	{"*c", "abc"},
	{"a*", "a"},
	{"a*", "abc"},
	{"a*", "ab/c"},
	{"a*/b", "abc/b"},
	{"a*/b", "a/c/b"},
	{"a*b*c*d*e*/f", "axbxcxdxe/f"},
	{"a*b*c*d*e*/f", "axbxcxdxexxx/f"},
	{"a*b*c*d*e*/f", "axbxcxdxe/xxx/f"},
	{"a*b*c*d*e*/f", "axbxcxdxexxx/fff"},
	{"a*b?c*x", "abxbbxdbxebxczzx"},
	{"a*b?c*x", "abxbbxdbxebxczzy"},
	{"ab[c]", "abc"},
	{"ab[b-d]", "abc"},
	{"ab[e-g]", "abc"},
	{"ab[^c]", "abc"},
	{"ab[^b-d]", "abc"},
	{"ab[^e-g]", "abc"},
	{"a\\*b", "a*b"},
	{"a\\*b", "ab"},
	{"a?b", "a\u263ab"},
	{"a[^a]b", "a\u263ab"},
	{"a???b", "a\u263ab"},
	{"a[^a][^a][^a]b", "a\u263ab"},
	{"[a-\u03b6]*", "\u03b1"},
	{"*[a-\u03b6]", "A"},
	{"a?b", "a/b"},
	{"a*b", "a/b"},
	{"[\\]a]", "]"},
	{"[\\-]", "-"},
	{"[x\\-]", "x"},
	{"[x\\-]", "-"},
	{"[x\\-]", "z"},
	{"[\\-x]", "x"},
	{"[\\-x]", "-"},
	{"[\\-x]", "a"},
	{"[]a]", "]"},
	{"[-]", "-"},
	{"[x-]", "x"},
	{"[x-]", "-"},
	{"[x-]", "z"},
	{"[-x]", "x"},
	{"[-x]", "-"},
	{"[-x]", "a"},
	{"\\", "a"},
	{"[a-b-c]", "a"},
	{"[", "a"},
	{"[^", "a"},
	{"[^bc", "a"},
	{"a[", "a"},
	{"a[", "ab"},
	{"a[", "x"},
	{"a/b[", "x"},
	{"*x", "xxx"},
}

// goJoinPairs are the two element cases of Go's jointests (path_test.go).
var goJoinPairs = [][2]string{
	{"a", "b"}, {"a", ""}, {"", "b"}, {"/", "a"}, {"/", ""}, {"a/", "b"}, {"a/", ""},
}

// pathAlphabet is the pieces random paths are made of: empty segments,
// dots, dot-dot, hidden files, extensions, doubled separators and a
// non-ASCII name.
var pathAlphabet = []string{"", "a", "b", "c", "dir", "file", "x.go", ".", "..", ".hidden", "a.b", "é"}

// pathRandom is a seeded random path of up to six pieces.
func pathRandom(r *rand.Rand) string {
	var b strings.Builder
	n := r.Intn(6)
	for i := 0; i < n; i++ {
		b.WriteString(pathAlphabet[r.Intn(len(pathAlphabet))])
		if r.Intn(3) > 0 {
			b.WriteString("/")
		}
	}
	switch r.Intn(8) {
	case 0:
		return "/" + b.String()
	case 1:
		return b.String() + "/"
	}
	return b.String()
}

// pathPatternAlphabet is the pieces random patterns are made of: stars,
// question marks, byte classes (valid and not), escapes, and literals.
var pathPatternAlphabet = []string{"*", "*", "?", "a", "b", "c", "/", "[a-c]", "[^a]", "[", "]", "-", `\*`, `\\`, "abc", "é", "."}

// pathRandomPattern is a seeded random pattern of up to six pieces.
func pathRandomPattern(r *rand.Rand) string {
	var b strings.Builder
	n := r.Intn(6)
	for i := 0; i < n; i++ {
		b.WriteString(pathPatternAlphabet[r.Intn(len(pathPatternAlphabet))])
	}
	return b.String()
}

// goRelPairs are path/filepath/path_test.go's reltests (root, path),
// Unix rows (Copyright 2009 The Go Authors, BSD-style license).
var goRelPairs = [][2]string{
	{"a/b", "a/b"}, {"a/b/.", "a/b"}, {"a/b", "a/b/."}, {"./a/b", "a/b"}, {"a/b", "./a/b"},
	{"ab/cd", "ab/cde"}, {"ab/cd", "ab/c"}, {"a/b", "a/b/c/d"}, {"a/b", "a/b/../c"}, {"a/b/../c", "a/b"},
	{"a/b/c", "a/c/d"}, {"a/b", "c/d"}, {"a/b/c/d", "a/b"}, {"a/b/c/d", "a/b/"}, {"a/b/c/d/", "a/b"},
	{"a/b/c/d/", "a/b/"}, {"../../a/b", "../../a/b/c/d"}, {"/a/b", "/a/b"}, {"/a/b/.", "/a/b"}, {"/a/b", "/a/b/."},
	{"/ab/cd", "/ab/cde"}, {"/ab/cd", "/ab/c"}, {"/a/b", "/a/b/c/d"}, {"/a/b", "/a/b/../c"}, {"/a/b/../c", "/a/b"},
	{"/a/b/c", "/a/c/d"}, {"/a/b", "/c/d"}, {"/a/b/c/d", "/a/b"}, {"/a/b/c/d", "/a/b/"}, {"/a/b/c/d/", "/a/b"},
	{"/a/b/c/d/", "/a/b/"}, {"/../../a/b", "/../../a/b/c/d"}, {".", "a/b"}, {".", ".."}, {"", "../../."},
	{"..", "."}, {"..", "a"}, {"../..", ".."}, {"a", "/a"}, {"/a", "a"},
}

// goIsLocalPaths are path/filepath/path_test.go's islocaltests.
var goIsLocalPaths = []string{"", ".", "..", "../a", "/", "/a", "/a/../..", "a", "a/../a", "a/", "a/.", "a/./b/./c", "a/../b:/../../c"}

func pathCorpus() string {
	r := rand.New(rand.NewSource(43))
	var o strings.Builder
	o.WriteString(header("Go's path package (and path/filepath's Rel and IsLocal, reltests and islocaltests) on the inputs of path/path_test.go (cleantests, splittests, jointests, exttests, basetests, dirtests, isAbsTests) and path/match_test.go (matchTests), and on seeded random paths, against path's clean, split, join, dir, base, ext, is_abs and is_match (Go's path tests are Copyright 2009 The Go Authors, BSD-style license)"))
	o.WriteString("\nuse std/path\n")

	// the inputs: the replaced corpus's, Go's table inputs, and seeded
	// randoms
	var inputs []string
	seen := map[string]bool{}
	add := func(s string) {
		s = textOf(s)
		if !seen[s] {
			seen[s] = true
			inputs = append(inputs, s)
		}
	}
	for _, s := range pathLegacyInputs {
		add(s)
	}
	for _, s := range goSplitPaths {
		add(s)
	}
	for _, s := range goIsAbsPaths {
		add(s)
	}
	for _, s := range []string{"", "/", "//", "///", ".", "./", "../", "a//b//c", "a/b/", "/a/./b/../c", "x/../../y"} {
		add(s)
	}
	// dir's edges: it cleans the prefix before the last `/` without that
	// `/` (repeated slashes, a root prefix, a dot or dot-dot element last)
	for _, s := range []string{"a//b", "//a", "///a", "a//", "/a/", "a/b//", "//a//b", "../a//b", "/../a", "a/../b", "./a", "a/./b", "/./a", "..//a", "a/..//b"} {
		add(s)
	}
	// clean's kept elements past 8 (its list form): deep paths with `..`
	// late and early, and leading `..` of a relative path
	for _, s := range []string{"a/b/c/d/e/f/g/h/i", "/a/b/c/d/e/f/g/h/i/j/k/l/", "a/b/c/d/e/f/g/h/i/../j/./k", "/a/b/c/d/e/f/g/h/i/../../../x", "../../../../../../../../../a", "../../a/b/c/d/e/f/g/h/i/j/..", "a/b/c/d/e/f/g/h/../../../../../../../../..", "/a/./b/./c/./d/./e/./f/./g/./h/./i/./"} {
		add(s)
	}
	for i := 0; i < 1200; i++ {
		add(pathRandom(r))
	}

	o.WriteString("\n/// (p, Go's Clean, Dir, Base and Ext)\nconst CONV_CASES: List[(Str, Str, Str, Str, Str)] = [\n")
	for _, s := range inputs {
		fmt.Fprintf(&o, "  (%s, %s, %s, %s, %s),\n", xq(s), xq(path.Clean(s)), xq(path.Dir(s)), xq(path.Base(s)), xq(path.Ext(s)))
	}
	o.WriteString("]\n")

	o.WriteString("\n/// (p, Go's Split: dir and file)\nconst SPLIT_CASES: List[(Str, Str, Str)] = [\n")
	for _, s := range inputs {
		d, f := path.Split(s)
		fmt.Fprintf(&o, "  (%s, %s, %s),\n", xq(s), xq(d), xq(f))
	}
	o.WriteString("]\n")

	o.WriteString("\n/// (a, b, Go's Join)\nconst JOIN_CASES: List[(Str, Str, Str)] = [\n")
	seenJoin := map[[2]string]bool{}
	join := func(a, b string) {
		a, b = textOf(a), textOf(b)
		if seenJoin[[2]string{a, b}] {
			return
		}
		seenJoin[[2]string{a, b}] = true
		fmt.Fprintf(&o, "  (%s, %s, %s),\n", xq(a), xq(b), xq(path.Join(a, b)))
	}
	for _, p := range pathLegacyJoins {
		join(p[0], p[1])
	}
	for _, p := range goJoinPairs {
		join(p[0], p[1])
	}
	for i := 0; i < 600; i++ {
		join(pathRandom(r), pathRandom(r))
	}
	o.WriteString("]\n")

	o.WriteString("\n/// (base, target, Go's filepath.Rel on Unix; \"err\" where it errors)\nconst REL_CASES: List[(Str, Str, Str)] = [\n")
	rel := func(a, b string) {
		a, b = textOf(a), textOf(b)
		w, err := filepath.Rel(a, b)
		if err != nil {
			w = "err"
		}
		fmt.Fprintf(&o, "  (%s, %s, %s),\n", xq(a), xq(b), xq(w))
	}
	for _, p := range goRelPairs {
		rel(p[0], p[1])
	}
	for _, p := range goJoinPairs {
		rel(p[0], p[1])
	}
	for i := 0; i < 600; i++ {
		a := pathRandom(r)
		rel(a, pathRandom(r))
		// a target under or beside the base
		rel(a, a+"/"+pathRandom(r))
	}
	o.WriteString("]\n")

	o.WriteString("\n/// (p, Go's filepath.IsLocal on Unix)\nconst IS_LOCAL_CASES: List[(Str, Bool)] = [\n")
	for _, s := range append(append([]string{}, goIsLocalPaths...), inputs...) {
		s = textOf(s)
		fmt.Fprintf(&o, "  (%s, %v),\n", xq(s), filepath.IsLocal(s))
	}
	o.WriteString("]\n")

	o.WriteString("\n/// (p, Go's IsAbs)\nconst IS_ABS_CASES: List[(Str, Str)] = [\n")
	for _, s := range inputs {
		w := "false"
		if path.IsAbs(s) {
			w = "true"
		}
		fmt.Fprintf(&o, "  (%s, %s),\n", xq(s), xq(w))
	}
	o.WriteString("]\n")

	o.WriteString("\n/// (pattern, name, Go's Match; \"err\" when it reports ErrBadPattern)\nconst MATCH_CASES: List[(Str, Str, Str)] = [\n")
	seenMatch := map[[2]string]bool{}
	match := func(pat, name string) {
		pat, name = textOf(pat), textOf(name)
		if seenMatch[[2]string{pat, name}] {
			return
		}
		seenMatch[[2]string{pat, name}] = true
		w := "false"
		ok, err := path.Match(pat, name)
		if err != nil {
			w = "err"
		} else if ok {
			w = "true"
		}
		fmt.Fprintf(&o, "  (%s, %s, %s),\n", xq(pat), xq(name), xq(w))
	}
	for _, c := range goMatchCases {
		match(c[0], c[1])
	}
	for i := 0; i < 1000; i++ {
		match(pathRandomPattern(r), pathRandom(r))
	}
	o.WriteString("]\n")

	// SplitList, ToSlash and FromSlash as the generating host's filepath
	// reads them (Unix: ':' separates, and the slash conversions are the
	// identity); the Windows rows are std/path's module tests.
	o.WriteString("\n/// (p, Go's filepath.SplitList joined by \\u{0}, ToSlash and FromSlash on Unix)\nconst SEP_CASES: List[(Str, Str, Str, Str)] = [\n")
	for _, s := range []string{"", "a", ":", "a:b", "a::b", "a:b:", "::", "/a/b", "a\\b"} {
		fmt.Fprintf(&o, "  (%s, %s, %s, %s),\n", xq(s), xq(strings.Join(filepath.SplitList(s), "\x00")), xq(filepath.ToSlash(s)), xq(filepath.FromSlash(s)))
	}
	o.WriteString("]\n")

	// Abs of absolute paths only: a relative one reads the working
	// directory, which the corpus's differ.
	o.WriteString("\n/// (p, Go's filepath.Abs of an absolute p, the same on every Unix host)\nconst ABS_CASES: List[(Str, Str)] = [\n")
	for _, s := range []string{"/", "/x", "/a/../b", "/a/./b//c/", "/../x", "//x", "/a/b/../../../c"} {
		w, err := filepath.Abs(s)
		if err != nil {
			w = "err"
		}
		fmt.Fprintf(&o, "  (%s, %s),\n", xq(s), xq(w))
	}
	o.WriteString("]\n")

	evalSymlinksCorpus(&o)
	o.WriteString(pathTests)
	return o.String()
}

// The tree of Go's path/filepath TestEvalSymlinks (EvalSymlinksTestDirs,
// with issue 23444's), under es/, plus a link loop and a file in the
// middle of a path: (path, link target or "" for a directory, or "file").
var esTree = [][2]string{
	{"test", ""}, {"test/dir", ""}, {"test/dir/link3", "../../"}, {"test/link1", "../test"}, {"test/link2", "dir"},
	{"test/linkabs", "/"}, {"test/link4", "../test2"}, {"test2", "test/dir"},
	{"src", ""}, {"src/pool", ""}, {"src/pool/test", ""}, {"src/versions", ""}, {"src/versions/current", "../../version"},
	{"src/versions/v1", ""}, {"src/versions/v1/modules", ""}, {"src/versions/v1/modules/test", "../../../pool/test"},
	{"version", "src/versions/v1"},
	{"loop1", "loop2"}, {"loop2", "loop1"}, {"f.txt", "file"}, {"tofile", "f.txt"}, {"dangling", "nothere"},
}

// esCases: Go's EvalSymlinksTests inputs, then errors and odd forms.
var esCases = []string{
	"test", "test/dir", "test/dir/../..", "test/link1", "test/link2", "test/link1/dir", "test/link2/..",
	"test/dir/link3", "test/link2/link3/test", "test/linkabs", "test/link4/..", "src/versions/current/modules/test",
	"loop1", "loop1/x", "missing", "test/missing/x", "f.txt", "f.txt/x", "tofile", "tofile/x", "dangling",
	"./test//link2/", "test/../test2", "..", "test2/link3/test/link1",
}

// evalSymlinksCorpus builds esTree in a temporary directory and records
// Go's filepath.EvalSymlinks of es/CASE from inside it: the path, or the
// error's kind (NotFound, NotDir, or the text of any other).
func evalSymlinksCorpus(o *strings.Builder) {
	dir, err := os.MkdirTemp("", "es")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	for _, e := range esTree {
		p := filepath.Join(dir, "es", e[0])
		switch e[1] {
		case "":
			err = os.MkdirAll(p, 0o755)
		case "file":
			err = os.WriteFile(p, []byte("x"), 0o644)
		default:
			err = os.Symlink(e[1], p)
		}
		if err != nil {
			panic(err)
		}
	}
	wd, _ := os.Getwd()
	if err := os.Chdir(dir); err != nil {
		panic(err)
	}
	defer os.Chdir(wd)
	o.WriteString("\n/// The tree under es/ (Go's TestEvalSymlinks dirs and links, a loop, a file): path, link target, \"\" for a directory, or \"file\"\nconst ES_TREE: List[(Str, Str)] = [\n")
	for _, e := range esTree {
		fmt.Fprintf(o, "  (%q, %q),\n", e[0], e[1])
	}
	o.WriteString("]\n\n/// (es/CASE, Go's filepath.EvalSymlinks: the path, or err NotFound, err NotDir, err TEXT)\nconst ES_CASES: List[(Str, Str)] = [\n")
	for _, c := range esCases {
		got, err := filepath.EvalSymlinks("es/" + c)
		switch {
		case err == nil:
		case errors.Is(err, fs.ErrNotExist):
			got = "err NotFound"
		case errors.Is(err, syscall.ENOTDIR):
			got = "err NotDir"
		default:
			got = "err " + err.Error()
		}
		fmt.Fprintf(o, "  (%q, %q),\n", "es/"+c, got)
	}
	o.WriteString("]\n")
}

const pathTests = `
test "eval_symlinks is Go's filepath.EvalSymlinks on its test tree" {
  os.fs.remove_all("es").ok() ?? ()
  for (p, kind) in ES_TREE {
    let at = "es/${p}"
    match kind {
      "" => os.fs.create_dir_all(at)?
      "file" => os.fs.write(at, b"x")?
      _ => os.fs.symlink(kind, at)?
    }
  }
  var bad: List[(Str, Str, Str)] = []
  for (c, want) in ES_CASES {
    let got = match path.eval_symlinks(os.fs, c) {
      Ok(s) => s
      Err(FsErr.NotFound(_)) => "err NotFound"
      Err(FsErr.NotDir(_)) => "err NotDir"
      Err(FsErr.Io(_, m)) => "err ${m}"
      Err(e) => "err ${e.display()}"
    }
    if got != want {
      bad.push((c, got, want))
    }
  }
  expect(bad) == []
}

fn show(bad: List[(Str, Str, Str, Str)]) -> List[(Str, Str, Str, Str)] {
  bad[0..(if bad.len() < 25 { bad.len() } else { 25 })]
}

test "clean, dir, base and ext are Go's" {
  var bad: List[(Str, Str, Str, Str)] = []
  for (p, cl, di, ba, ex) in CONV_CASES {
    if path.clean(p) != cl {
      bad.push(("clean", p, path.clean(p), cl))
    }
    if path.dir(p) != di {
      bad.push(("dir", p, path.dir(p), di))
    }
    if path.base(p) != ba {
      bad.push(("base", p, path.base(p), ba))
    }
    if path.ext(p) != ex {
      bad.push(("ext", p, path.ext(p), ex))
    }
  }
  expect(show(bad)) == []
}

test "split is Go's Split" {
  var bad: List[(Str, Str, Str, Str)] = []
  for (p, d, f) in SPLIT_CASES {
    let (gd, gf) = path.split(p)
    if gd != d || gf != f {
      bad.push((p, "${gd}\u{0}${gf}", "${d}\u{0}${f}", "${d}\u{1}${f}"))
    }
  }
  expect(show(bad)) == []
}

test "join is Go's Join" {
  var bad: List[(Str, Str, Str, Str)] = []
  for (a, b, want) in JOIN_CASES {
    let got = path.join(a, b)
    if got != want {
      bad.push((a, b, got, want))
    }
  }
  expect(show(bad)) == []
}

test "rel is Go's filepath.Rel" {
  var bad: List[(Str, Str, Str, Str)] = []
  for (a, b, want) in REL_CASES {
    let got = path.rel(a, b) ?? "err"
    if got != want {
      bad.push((a, b, got, want))
    }
  }
  expect(show(bad)) == []
}

test "is_local is Go's filepath.IsLocal" {
  var bad: List[(Str, Str, Str, Str)] = []
  for (p, want) in IS_LOCAL_CASES {
    if path.is_local(p) != want {
      bad.push((p, "", "${!want}", "${want}"))
    }
  }
  expect(show(bad)) == []
}

test "is_abs is Go's IsAbs" {
  var bad: List[(Str, Str, Str, Str)] = []
  for (p, want) in IS_ABS_CASES {
    let got = "${path.is_abs(p)}"
    if got != want {
      bad.push((p, "", got, want))
    }
  }
  expect(show(bad)) == []
}

test "match is Go's Match" {
  var bad: List[(Str, Str, Str, Str)] = []
  for (pat, name, want) in MATCH_CASES {
    let got = match path.is_match(pat, name) {
      Ok(v) => "${v}"
      Err(_) => "err"
    }
    if got != want {
      bad.push((pat, name, got, want))
    }
  }
  expect(show(bad)) == []
}

test "a view of a longer text is Go's" {
  var bad: List[(Str, Str, Str, Str)] = []
  for (p, cl, di, ba, ex) in CONV_CASES {
    let long = "<<" + p + ">>"
    let v = long[2..(long.len() - 2)]
    if path.clean(v) != cl {
      bad.push(("clean", p, path.clean(v), cl))
    }
    if path.dir(v) != di {
      bad.push(("dir", p, path.dir(v), di))
    }
    if path.base(v) != ba {
      bad.push(("base", p, path.base(v), ba))
    }
    if path.ext(v) != ex {
      bad.push(("ext", p, path.ext(v), ex))
    }
    let (sd, sf) = path.split(v)
    let (d, f) = path.split(p)
    if sd != d || sf != f {
      bad.push(("split", p, "${sd}\u{0}${sf}", "${d}\u{0}${f}"))
    }
    if path.is_abs(v) != path.is_abs(p) {
      bad.push(("is_abs", p, "${path.is_abs(v)}", "${path.is_abs(p)}"))
    }
  }
  expect(show(bad)) == []
}

test "split_list, to_slash and from_slash are Go's filepath on Unix" {
  var bad: List[(Str, Str, Str, Str)] = []
  for (p, want, slash, back) in SEP_CASES {
    let got = path.split_list(p).join("\u{0}")
    if got != want {
      bad.push((p, got, want, ""))
    }
    if path.to_slash(p) != slash {
      bad.push(("ToSlash", p, path.to_slash(p), slash))
    }
    if path.from_slash(p) != back {
      bad.push(("FromSlash", p, path.from_slash(p), back))
    }
  }
  expect(show(bad)) == []
}

test "abs of an absolute path is Go's filepath.Abs" {
  var bad: List[(Str, Str, Str, Str)] = []
  for (p, want) in ABS_CASES {
    let got = path.abs(os.fs, p) ?? e => "err ${e.display()}"
    if got != want {
      bad.push((p, got, want, ""))
    }
  }
  expect(show(bad)) == []
}
`
