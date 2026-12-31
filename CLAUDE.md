# ltr8-uuid-go — RFC 9562 UUIDs

A Go package, `uuids`, that reads, writes and inspects a UUID: RFC 9562's text, or by a format's
form the 32 digits alone or that text inside braces, its variant, its version and its time. It
makes no UUID.

`parse.go` holds the layout of each form and the scan of the text in it, of a `string` and of a
`[]byte` alike, and the read of octets, `format.go` the forms, the options, the format with its
reads and writes, and the caller's refusals, `errors.go` the library's refusals, and `inspect.go`
the variant, the version and the time. It has no dependency but ltr8-unicode-units, for the count of
code points in a refusal's message: a UUID is the standard library's `uuid.UUID`, which came with Go
1.27, and the package never delegates a read of text to the standard library's `uuid.Parse`, which
reads more than RFC 9562's text.

`README.md` is the account a consumer reads.

This repository is the Go port of the ltr8-uuid project, one library in several languages,
managed from its hub, `../ltr8-uuid` ([ltr8-io/ltr8-uuid](https://github.com/ltr8-io/ltr8-uuid)).
The hub holds what every port shares:

- the issues, for every port: this repository takes none and keeps no list of outstanding work;
- `conformance/` — the suite that says the ports agree;
- `docs/surface.md` — each question's name in each language;
- `docs/answers.md` — the answers a port could give differently and still seem right;
- `docs/differences.md` — the differences that are deliberate;
- `docs/releasing.md` — the rules every release keeps.

Five rules are the project's:

- **No port is the reference.** Where two ports differ is settled by RFC 9562, and never by what
  another port answers. What the hub does not answer is asked there.
- **The value's type is the language's, where it has one**: `uuid.UUID`. The package defines no
  type for a UUID. It reads the text itself and adds what the type lacks as functions over it.
- **A read and a write refuse with a typed error** that carries a stable reason and an index, or
  the option broken. They are the contract between ports; the message is this port's own.
- **A change starts from an issue at the hub**, which a commit and a pull request name as
  `Refs ltr8-io/ltr8-uuid#N` and never close: an issue that names ports is closed at the hub, when
  its fix is released in every port it names. No issue is opened here, and no pull request is
  taken from outside the project (`CONTRIBUTING.md`): a change is made in every port at once.
- **The `MAJOR.MINOR` is the project's**, the same in every port, and the patch is this port's own.
  No file of the build holds this module's version: a Go module's version is its tag, and the owner
  agrees one first.

## Build

**This list is the CI job, in order** (`.github/workflows/ci.yml`).

```bash
./scripts/fetch-references.sh      # the hub's suite and its tools, at the pinned commit
test -z "$(gofmt -l .)"
go mod tidy -diff
go vet ./...
go test ./...
go test -run '^$' -fuzz FuzzParse -fuzztime 30s -fuzzminimizetime 10x .
go test -race -run 'TestAFormatIsSafeForConcurrentUse' .
GOARCH=386 go test ./...           # where an int has 32 bits; it runs on x86 alone
```

CI runs the job on Go 1.27.0, the oldest `go.mod` admits, named `Go 1.27.0`, and on the newest
1.27, named `Go 1.27`. The standard library's `uuid` came with 1.27, so there is no older release
to test. `GOTOOLCHAIN=go1.27.0 go test ./...` runs another Go than the one installed.

The suite is pinned by its commit in `scripts/fetch-references.sh`, which writes it to the
checkout's `PIN`, and moving it is a change like any other. **A suite that is not fetched fails the
tests**, and is never skipped. The reader's plants run the hub's own tool on `python3`, or on the
Python that `LTR8_HUB_TOOLS_PYTHON` names, of 3.13 or later; a tool that fails fails the test.
`LTR8_HUB_UUID` names another checkout of the hub, so that this port is tested on a change to the
suite before the pin moves. A text that the fuzzing finds at fault is written to `testdata/fuzz/`,
and is committed with the fix.

## A change

All work goes through a pull request: a branch off `main`, a pull request against `main`, and
nothing committed to `main` directly. A commit to a branch waits for nothing. A pull request of code
is assessed by an agent that did not write it. The manager merges it.

Before a pull request, run these and report the results:

1. **The CI job, every step and in its order** (Build), on both versions of Go. Count the cases the
   suite's reader ran, and those it skipped.
2. **A rule that an invariant names is broken, and its test is seen to fail.** A fix's test fails
   without the fix.
3. **Comments in every edited file say why, never what** (Conventions).
4. **`README.md`, `CHANGELOG.md` and the invariants below say what the library now does.**
5. **A change to the surface is a change to the hub's `docs/surface.md` too**, and a difference
   from the other ports is an entry of its `docs/differences.md`.

A commit ends with `Refs ltr8-io/ltr8-uuid#N`, where the hub has an issue, then the co-author
line. CI is matched to the head commit: `gh run list --commit "$(git rev-parse HEAD)"`.

## Releasing

A release waits for the owner's word. **A tag `vX.Y.Z` is the release**: there is no registry to
hold it for a review, and Go's module proxy keeps for good the first copy it is asked for. So no tag
is made here before that word. A Go port is tagged with a minor or major version only when every
port of the project is ready, and with a patch when it is ready itself.

1. A pull request gives the changelog's `## Unreleased` section the version and the day,
   `## <version> - <YYYY-MM-DD>`, and gives the README its install line,
   `go get ltr8.io/uuid@v<version>`, in place of "Nothing is released yet". No file holds a version:
   the version of a module is its tag.
2. Once CI is green for its merge commit on `main`, matched by SHA, and on the owner's word, that
   commit is tagged `v<version>`. Pushing the tag is the owner's own act, and the tag is the
   release. A tag is never moved or used again.
3. After it, the proxy is asked once for the version,
   `GOPROXY=proxy.golang.org go list -m ltr8.io/uuid@v<version>`, so that pkg.go.dev shows it.

The standards' `docs/port-setup.md`, Go, Release, lists the rest.

## Conventions

- Go 1.27.0 and one dependency, `ltr8.io/unicode-units` 1.0.1, for the tests too. No `unsafe` and
  no `syscall`, but in `guard_test.go`, which holds a refusal to the very string it is handed and a
  read to the bytes it may read (`TestNoDependency`), and the shared reader of `hubsuite/`, which
  knows a string by its memory.
- **A comment says why, never what.** Present tense, current contract: no dates, no "used to", no
  "no longer". An edit deletes the comments it makes untrue. A doc comment of the public surface is
  the one place a comment says what.
- A behaviour is pinned by a test that asserts results exactly, and a message is compared whole.
- No test reads a clock: a rule that a read looks no further than a place is held by an answer that
  what follows the place does not change.
- No literal control, BOM, NEL, LS or PS character in source or tests: an escape.
- Prose wraps at 100 columns, tables and URLs apart. `gofmt` wraps no line, so the length of a
  comment is held by `TestLinesAreWithin100Columns`.
- The least is public (`TestThePublicSurface`): a function can be added after 1.0.0 and not removed.

## Invariants

Each is easy to break silently; the test that holds it is named.

- **Every case of the hub's suite runs and passes**, but the two of a lone surrogate
  (`TestTheSuitePasses`). The port declares that it lacks `lone_surrogates`: its text is bytes, and
  a lone surrogate has none. The three that look like one are no UTF-8, and are refused as any such
  are (`TestBytesThatLookLikeALoneSurrogate`). The suite is asked by the reader of case format
  version 3 in `hubsuite/`, of package `hubsuite_test`, of tests alone. Its `adapter_test.go` is the
  one file of it that names this library: it states the library as the reader asks it, and the
  figures of the run at the pin, each entry point's questions exactly. Every other file of
  `hubsuite/` is the same in every Go port of the family, and names no library
  (`TestTheSharedFilesNameNoLibrary`). Each case is asked of every read in each of its forms, a
  string, a range of one among octets of no UTF-8 and among characters the format reads, and octets
  whole, among others, with room past them and cut at their end; of the format of its options, of
  the standard one where it has none, and of one made with the reader's caller refusals; of
  `AppendString`; and an accepted value of every write, into a destination with room and into a
  full one. The variant and the version bits a caller's refusal of a constraint is handed, which
  the case format has no key for, are held by the adapter to the UUID of the text it is handed: of
  a read, the case's input; of a write, the spelling of the case's value. The conversion of an
  accepted UUID's octets back to it, `FromBytes`, is asked of every accepted case. The line states
  every figure (`TestTheLineStatesEveryFigure`). The figures are those a count of the case files
  makes (`TestTheFiguresAreCountedFromTheCases`), and a run is held to them exactly
  (`TestTheFiguresOfTheAdapterAreHeld`). The suite is at its pin, and a checkout at another commit
  or of none is a fault, never a skip; a git checkout is held by its HEAD and its status
  (`TestACheckoutAtAnotherCommitOrNoneIsAFault`, `TestAGitCheckoutIsHeldByItsCommitAndItsStatus`,
  `TestTheEnvironmentNamesACheckoutHeldToThePin`, `TestTheScriptFetchesThePin`,
  `TestNoTestIsSkipped`). The shared `TestMain` refuses a `-run` or a `-skip` that leaves out
  `TestTheSuitePasses`, and `-short`, so that one test is run beside it, as
  `go test -run 'TestTheSuitePasses|TestName' ./hubsuite/`
  (`TestASelectionThatLeavesOutTheSuiteIsRefused`). An allowed difference is judged both ways
  (`TestAnAllowedDifferenceIsJudgedBothWays`).
- **The reader fails what is wrong.** Each plant of the hub's own tool, of an answer, of a layout
  and of a write, fails it by the hold its note names (`TestEachPlantOfTheHubFailsByItsHold`), and
  so does each table of the README it reads, planted (`TestEachTableOfTheReadmeIsHeldBothWays`).
  Each entry point planted wrong, or left out, fails its case, and so does the library's refusal in
  place of the reader's caller refusal (`TestEachEntryPlantedWrongFails`,
  `TestEachEntryLeftOutFails`, `TestALibraryRefusalInPlaceOfACallersFails`). The reader's own tests
  ask a made-up library of `hubsuite/madeup_test.go` through a made-up hub, and plant a fault of
  each hold in it: an answer, a refusal held whole, nothing of the input in a refusal of a read or a
  write, a caller's refusal handed what the shape names, a spelling out of bounds and its read back,
  ranges and octets as Go has them, checks that agree, and a difference
  (`TestTheMadeUpSuitePasses`, `TestEachFaultOfTheLibraryFailsByItsHold`,
  `TestEveryPlantIsOfTheLibrary`, `TestAWritersReasonGivenAsALimitIsHeldByName`,
  `TestTheEntriesOfTheMadeUpLibraryAreHeld`, `TestTheMadeUpFiguresAreCountedFromTheCases`,
  `TestEachTableOfTheMadeUpReadmeIsHeldBothWays`, `TestTheListingIsHeldToTheReadmeBothWays`,
  `TestAMadeUpCheckoutAtAnotherCommitIsAFault`, `TestAMadeUpDifferenceIsHeldBothWays`,
  `TestEachExportIsAskedOrSetAside`, `TestWhatIsNotHeldIsListed`,
  `TestARefusalOfAnotherPackageIsAFault`, `TestTheSurroundingsOfARangeAreHeld`,
  `TestAQuestionTheShapeDoesNotAskIsAFault`, `TestEachArgumentTheShapeNamesIsHanded`,
  `TestAWriteThatIsAFunctionIsNamedForIt`, `TestARefusalThatWrapsIsHeldToWhatTheAdapterStates`,
  `TestACaseSkippedByTwoDeclarationsIsCountedOnce`,
  `TestAnAnswerPlantedOnASkippedCaseIsPlantedAgain`, `TestTheFormsOfAReadAreHeld`,
  `TestABoundHandedIsHeldThoughTheAdapterReadsItNot`, `TestTheFigureOfAnOptionIsHeld`,
  `TestContinuesAreHeldToCharactersTheFormatReads`, `TestAWriteWithNoSpellingIsListed`,
  `TestAFigureOfNoNameAskedIsAFault`, `TestOctetsAreCountedByMaximalSubparts`,
  `TestThePartsHiddenAreHeldOfAReadThatIsAFunction`, `TestAStringOfBase16IsReadAsOctets`,
  `TestAWriteThatIsAFunctionAnswersAText`, `TestTheProseOfTheLengthsIsHeldOfMaxLengthAlone`,
  `TestTheCountedFiguresHoldEachName`, `TestEachPartOfARefusalAndAValueIsHeld`,
  `TestALengthRowWithAnOptionHoldsTheCasesThatSetIt`,
  `TestALimitOfTwoEndsHoldsATextToTheEndItBreaks`, `TestTwoMapsOfJSONAreTheSameOnlyByEveryKey`,
  `TestALengthOfNeitherEndIsBrokenByAnyOtherCount`,
  `TestThePartnerOfACaseIsOfItsFormatOptionsAndBound`, `TestTheRefusalACaseAsksIsOfItsKind`,
  `TestTheSmallRulesOfAPortsRefusal`, `TestTheWordsOfARefusalAreHeldInEachForm`,
  `TestATextIsAlteredOnlyPastTheIndex`, `TestACapabilityIsKnownByEachThatNamesIt`,
  `TestTheFigureOfABoundIsOfItsOptionAndItsRow`,
  `TestARefusalInsideAnotherIsOfTheLibraryToADepth`, `TestTheToolsNoteOfNoPlantIsNoPlant`,
  `TestAWriteDeclinesOnlyForTheCauseStated`,
  `TestAWriteThatIsAFunctionTakesTheFormatOnlyWhereItsFirstParameterDoes`,
  `TestTheNotesAreOneLineOfEachKind`, `TestAConstraintInForceByARuleIsStated`,
  `TestAMemberOfATypeOfSeveralFormatsIsStatedOnce`, `TestACaseAskedInNoRangeIsListed`,
  `TestAnAnswerIsComparedByItsType`, `TestOneTypeMayBeTheRefusalOfSeveralKinds`,
  `TestAFigureOfSeveralValuesIsHeldByEach`, `TestAFigureOfTheReadmeIsReadWithItsUnit`,
  `TestTheDigitBoundOfAWriteIsHeld`, `TestARunIsJudgedByMovingItAndByTheWordsOfOtherCases`,
  `TestARunOfTheTextAWriteWouldWriteIsListed`, `TestARunOfAnOctetsCaseIsMovedInTheOctets`,
  `TestAFormatOfNoHiddenPartsIsListed`, `TestAReadWhoseReceiverTakesNoCallerIsStated`,
  `TestAFormIsNamedByItsFunction`, `TestAVariadicFunctionIsCalled`,
  `TestARefusalOfOptionsAtAStepIsStated`, `TestAWritersReasonGivenAsASyntaxRefusalIsStated`,
  `TestTheCaseOfAPlantThatNamesAFaultMayFail`, `TestACopyKeepsTheModeOfEachFile`,
  `TestEachWritePlantOfTheHubFailsTheMadeUpReaderByItsHold`, `TestARowOfNoIndexIsNoPlantOfAnIndex`,
  `TestAnEntryUnderNoOptionIsHeldToTheStandardFormat`,
  `TestAnAccessorOfFieldsIsCountedAndASetAsideNamesATest`). Each check of the suite's files and of
  its README, and each statement of the adapter, planted wrong in the made-up hub, is found
  (`TestEachFaultOfTheMadeUpSuiteIsFound`, `TestEachStatementOfTheMadeUpAdapterIsHeld`).
- **A format reads one text, its form's, and no other**: RFC 9562's of 36 characters where no
  form is given, with no braces, no `urn:uuid:`, no form without hyphens, no space; the 32 digits
  alone of `FormCompact`; and the 36 characters inside braces of `FormBraced`. The standard
  library's `uuid.Parse` reads all of them and more, so it is never called
  (`TestOtherFormsAreRefused`, `TestTheHostReadsWhatThisRefuses`,
  `TestEachFormRefusesAsTheHubStates`). The layouts are the forms' (`TestTheLayoutsAreTheForms`).
- **The format of no form is that of `FormHyphenated`**, and answers every read, check and write as
  `Standard` does (`TestTheFormatOfNoFormIsHyphenated`). A `Form` that is none of the three is
  refused when the format is made, judged first (`TestAFormThatIsNoneIsRefused`). The accessor
  answers the form in force (`TestTheFormAccessor`). The value is the same UUID under every form,
  and its own text is the host's (`TestTheValueIsTheSameUnderEveryForm`).
- **A digit is ASCII** (`TestDigitsAreASCII`).
- **The characters are judged before the length**, and an index counts bytes, every one before it
  ASCII (`TestCharactersAreJudgedBeforeTheLength`, `TestAnIndexCountsBytes`). A ranged read's
  index counts from the start of the whole text under every form
  (`TestARangedReadOfEachFormCountsFromTheWholeText`).
- **At most the form's length of a text is read to judge it**, 36, 32 or 38 bytes: what follows,
  of any length, changes no reason or index, and a refusal over a long text costs one allocation,
  and a count of its code points by ltr8-unicode-units
  (`TestTheScanReadsNoMoreThan36Bytes`, `TestTheScanOfEachFormReadsNoMoreThanItsLength`,
  `TestNothingPastThe36thByteChangesAnAnswer`, `TestARefusalOverALongTextAllocatesOnce`). A check,
  a quiet read and a caller's refusal of a read of a string read nothing past the form's length,
  which memory that faults past it holds (`TestNoReadLooksPast36Bytes`,
  `TestNoReadOfAFormLooksPastItsLength`). A caller's refusal of a read of octets is handed a copy of
  them to the range's end.
- **The read is held to a second reading**, apart from the library: regular expressions of each
  form's prefixes, and the fields read from the digits of the text in `math/big`. Random texts of
  each form and options, the edges of each field, and `FuzzParse`, which draws the form too, ask
  both of the standard format of every form (`TestRandomTextsAgainstASecondReading`,
  `TestRandomTextsOfEachFormAgainstASecondReading`, `TestFieldsAtTheEdgesAgainstASecondReading`,
  `TestRandomOptionsAgainstASecondReading`).
- **A message is compared whole**, and quotes none of the text (`TestMessages`). **A refusal holds
  nothing of the input**: a field is a reason, an index, a count or an option, and an error and its
  message are safe to log (`TestErrorsHoldNoText`). A text's length in a message is in code points,
  each ill-formed subpart one (`TestMessages`).
- **No read or write allocates but the error of a refusal**, the string a read of octets answers,
  and the text a caller's refusal of a write of a value is handed; a check and a quiet read make
  nothing, under every form (`TestNoReadAllocatesWhereItNeedNot`). The write of RFC 9562's text is
  apart from the others', so that it is inlined.
- **The variant is the leading bits of the ninth octet**, the Nil UUID's first (`TestVariants`).
- **The version is answered in the IETF variant alone**, as the field holds it, 0 and 9 to 15
  among them (`TestTheVersionIsOfTheIETFVariantAlone`).
- **The time is answered for versions 1, 6 and 7 of that variant alone**
  (`TestTheTimeIsOfThreeVersionsAlone`), in UTC. A version 1 follows the vector of RFC 9562
  Appendix A.1 (`TestVersion1FollowsTheVector`). A version 7 is read to the millisecond
  (`TestVersion7IsReadToTheMillisecond`). A time's milliseconds round toward the past
  (`TestMillisecondsRoundTowardThePast`).
- **The text and the order are the host's**, and a test names them so that a host that changes
  either is found: lower case, and the octets as unsigned numbers (`TestTheHostsOwnAnswers`).
- **Octets of any number but 16 are refused**, and none is dropped (`TestOctetsOfAnotherNumber`).
- **An option that is `nil` is not set, and one that is empty is refused.** A variant that is none
  of the four, a version outside 0 to 15, and versions beside variants without `IETF` are refused
  (`TestOptions`, which compares each message whole, and `TestAVersionOfAnotherWidth`). The format
  beside an error is nil (`TestOptions`). A list is a set (`TestAListIsASet`), of any length with
  repeats (`TestOptions`). Each option admits what it lists, alone (`TestEachOptionOnItsOwn`), and
  the variants are judged first (`TestWhichOptionRefuses`).
- **A format keeps none of the caller's slices, and changes none** (`TestAFormatKeepsNoSlice`). Its
  accessors answer the sets that hold in it, in a slice of their own, and a format made again of
  them reads and writes as it does (`TestTheAccessors`).
- **Every form of a read answers as `Parse` does**: of a range and of octets inside a larger text,
  quietly, by a value function and as the text given, and `AppendString` and every check with it,
  over the suite, the random texts and options, and `FuzzParse` (`checkForms`, of
  `TestRandomTextsAgainstASecondReading`, `TestRandomOptionsAgainstASecondReading` and `FuzzParse`,
  and `TestTheSuitePasses`).
- **The write rule**: what a format writes, in its form and in lower case, its read reads back as
  the same UUID,
  and what its read refuses of the text it would write the write refuses alike
  (`TestTheWriteRule`, `TestWritesUnderOptionsAgainstASecondReading`, `TestTheSuitePasses`). A
  refused write answers `dst` as it was and writes nothing past its length, and one that succeeds
  changes nothing below it (`TestAWriteLeavesWhatDstHeld`).
- **A caller's refusal is handed what its interface says**, the very string of a read of a string
  and a copy of the octets to the range's end, the variant and the version bits of the UUID, and
  is called only where a read or a write refuses (`TestACallersRefusalIsHandedWhatItSays`,
  `TestACallersRefusalIsHandedWhatItSaysUnderEachForm`, `TestARefusalIsHandedTheVeryText`). A
  write's refusal of a value is handed the form's text. One that answers nil panics
  (`TestARefusalThatAnswersNilPanics`), and a typed nil one is called as given
  (`TestATypedNilRefusalIsCalled`).
- **A read of octets keeps no reference to them** (`TestAReadOfOctetsKeepsNoReference`).
- **A range out of the text panics**, against the length of octets and not their capacity
  (`TestARangeOutOfTheTextPanics`), and so do a nil value function
  (`TestANilValueFunctionPanics`) and the zero `Format` (`TestTheZeroFormatPanics`).
- **A format is safe for any number of goroutines** (`TestAFormatIsSafeForConcurrentUse`, under
  `go test -race`).
- **A field's type binds to one read and one write by signature** (`tie/tie_test.go`).
- **A UUID and any one byte is refused for its length**
  (`TestAnyByteAfterAUUIDIsRefusedForTheLength`).
- **`Standard`, `StandardCompact` and `StandardBraced` admit every UUID, and a `Format` cannot be
  compared with `==`**
  (`TestZeroValues`, `TestWhatCannotBeCompared`).
- **The public surface is what `docs/surface.md` lists, and each name is documented**
  (`TestThePublicSurface`), by kind as well: the types are their own, an error is a pointer's, and
  the fields are exact, none embedded (`TestTheKindOfEachName`). **The one dependency is
  ltr8-unicode-units** (`TestNoDependency`).
- **The README's examples are the example tests** (`TestReadmeExamplesAreRun`).
- **No literal control character, and no prose line past 100 columns**
  (`TestNoLiteralControlCharacters`, `TestLinesAreWithin100Columns`).
