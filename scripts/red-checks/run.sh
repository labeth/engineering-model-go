#!/usr/bin/env bash
# Red checks of the Go API requirements REQ-EMG-189 to REQ-EMG-206 (the facade of ADR-EMG-079 to 081), of REQ-EMG-211
# (every file of this repository scores 10.0), of REQ-EMG-212 to REQ-EMG-218 (documents split over files), of
# REQ-EMG-220 to REQ-EMG-225 (rule rollout, ADR-EMG-095), of the acceptance records REQ-EMG-230 to REQ-EMG-237
# (ADR-EMG-230), of the integration fixes REQ-EMG-238 to REQ-EMG-249 (ADR-EMG-238, ADR-EMG-212, ADR-EMG-095) and of the
# v0.14.0 fixes REQ-EMG-250, REQ-EMG-251 and REQ-EMG-261 (the engine's own CUE module source, the sync notes), of the Kani proof
# evidence REQ-EMG-252 to REQ-EMG-260 (ADR-EMG-252), of the code index of the facade LoadBundle (REQ-EMG-262) and of the
# stale exception rows at product (REQ-EMG-161, REQ-EMG-176 and REQ-EMG-188, ADR-EMG-263) and of the process and method
# documents REQ-EMG-263 to REQ-EMG-274 (ADR-EMG-264), of the POA&M defers compared as sets of findings (REQ-EMG-223) and
# of the requirement kinds REQ-EMG-275 to REQ-EMG-279 (ADR-EMG-275) and of their Quint checks
# REQ-EMG-285 to REQ-EMG-291, of the data model diagrams generated from the CUE schema (REQ-EMG-292), of the AI decides
# option REQ-EMG-301 to REQ-EMG-304 (ADR-EMG-301), of the electronics checks REQ-EMG-310 to REQ-EMG-338, of the
# CUE registry default of REQ-EMG-047, REQ-EMG-064, REQ-EMG-068 and REQ-EMG-080, of the release manifest size of
# REQ-EMG-330 and of the enterprise record fields, step groups and
# extension document REQ-EMG-355 to REQ-EMG-359 (ADR-EMG-300 and ADR-EMG-302 to ADR-EMG-306), of the block
# designators REQ-EMG-361 (ADR-EMG-333), of the conditions of the ways out of a flow step REQ-EMG-362 and
# REQ-EMG-363 (ADR-EMG-334), of their flow view labels REQ-EMG-367 and of the stack layers, continuum tiers and
# placements REQ-EMG-364 to REQ-EMG-366 (ADR-EMG-335), of the events a flow step raises, their checks and the replay
# of the machines along a flow REQ-EMG-368 to REQ-EMG-373 (ADR-EMG-336), of the datasheet records and value sources
# REQ-EMG-374 to REQ-EMG-381 (ADR-EMG-337) and of the qualification document REQ-EMG-390 to REQ-EMG-400 (ADR-EMG-338).
#
# Every file here is a list of mutations of the engine's own source for red-check.mjs of engineering-flow: the
# requirement the mutation is evidence for, the file, the text to find and the text to put in its place. A mutation is
# RED when the tests named below fail on an assertion with it applied and pass without it; the tree is restored after
# each. The verdicts are written to .engflow/red-checks.jsonl (git-ignored), which `engws status-suggest` reads for the
# tree it runs on, so run this on the tree you want the status of:
#
#   RED_CHECK=path/to/engineering-flow/.github/engflow/red-check.mjs scripts/red-checks/run.sh
#
# It takes about an hour on a loaded machine (one test build per mutation). Exit 0 only when every mutation is RED.
set -u
cd "$(dirname "$0")/../.."
RED_CHECK=${RED_CHECK:-../engineering-flow/.github/engflow/red-check.mjs}
export GONOSUMDB='github.com/labeth/*'
status=0
export GOFLAGS=${GOFLAGS:--p=2}
check() { # check <mutations file> <go test arguments...>
  local file=$1; shift
  echo "=== scripts/red-checks/$file"
  node "$RED_CHECK" --mutations "scripts/red-checks/$file" -- go test -count=1 -p 1 "$@" || status=1
}
# The facade tests of the root package (api_*_test.go, facade_test.go) and the code lookup tests.
check go-api-root.json . -run 'TestBuildEntityIndex|TestDiff|TestLoadBundle|TestBuildTraceMatrix|TestContractItems|TestSortedContract|TestEvaluateRequirementLinks|TestGenerateComposition|TestWorkspaceLinkUsers|TestCatalogUsage|TestValidateBundle|TestFindCodeDefinitions|TestListCodeDeclarations|TestCodeDeclarationsOf|TestFacadeLoadsAndValidates'
# The tests of the internal functions the facade delegates to, which carry REQ-EMG-189 to REQ-EMG-193 too.
check internal-model.json ./internal/model -run 'TestEntityIndex|TestDiffEntityIndexes|TestDiffOf|TestDiffLists'
check internal-trace.json ./internal/trace -run 'TestDeltaOf'
check internal-reqlint.json ./internal/reqlint -run 'TestCatalogUsage'
check internal-codemap.json ./internal/codemap
check internal-engws.json ./internal/engws -run 'TestModelDiff'
# REQ-EMG-212 to REQ-EMG-218: documents split over files, write-back, revisions, normalize and removed fields.
check split-model.json ./internal/model -run 'TestSplit|TestDocuments|TestRemovedFields|TestNewEntity|TestCanonical|TestDocumentList|TestLoadBundleRejectsRemoved'
check split-reqdelta.json ./internal/reqdelta -run 'TestApplyRequirementsDeltaWritesTheFile|TestRequirementsDeltaFileNames'
check split-mcp.json ./internal/mcp -run 'TestModelDiagnoseAttributes|TestModelPatchWritesTheFile'
check split-engws.json ./internal/engws -run 'TestNormalize|TestLoadBundleAtRefReadsSplit'
check split-health.json ./internal/health -run 'TestParseModelPolicyReadsSplitDocuments'
# REQ-EMG-220 to REQ-EMG-225: rule rollout and the POA&M deferred set (ADR-EMG-095).
check internal-validate-rollout.json ./internal/validate -run 'TestRolloutMaturities|TestApplyTierPolicyAppliesTheEngineRollouts|TestEnforceNewDefersOnlyExactEntries|TestDefersNameFindingsByStableLocation|TestUnscopedDefersNameNoFinding|TestOverduePoamItemDefersNothingAndIsReported|TestIncompleteDefersAreRolledOut|TestEngineRolloutsFollowTheReleaseConvention|TestEveryNewRuleStartsInRollout'
check internal-engws-defers.json ./internal/engws -run 'TestCheckFailsOnAnUnusedDefer'
# REQ-EMG-211: a branchy function in a source file, in a test file, in a main package file, and a baseline entry.
check repository-floor.json ./cmd/enghealth -run 'TestEveryRepositoryFileScoresTen'
# REQ-EMG-230 to REQ-EMG-237: acceptance records of decisions, risks and threat scenarios, and the removed State alias.
check acceptance-validate.json ./internal/validate -run 'TestAuthoringContractShowsAcceptanceRecords|TestAcceptanceRecordNeedsIndependenceAndAFullRevision|TestAcceptedTierAndInformationClassDecisionsNeedAcceptedBy|TestActorNotPersonNamesModelsBotsAndAgents|TestAcceptanceActorMustBeAPerson|TestBlockAcceptanceNeedsARevision'
check acceptance-mcp.json ./internal/mcp -run 'TestModelEntityShowsAcceptanceRecords'
check acceptance-asciidoc.json ./internal/asciidoc -run 'TestDecisionRecordsShowAcceptedBy|TestGemaraChapterShowsRiskAcceptance|TestArchitectureDocumentShowsRiskAcceptance'
check acceptance-model.json ./internal/model -run 'TestNoStateAliasRemains'
# REQ-EMG-238 to REQ-EMG-245 (and REQ-EMG-247, REQ-EMG-248): the staged independence rule, a person's independence and actor, the acceptances that count, no
# tool writes an acceptance, published dependency manifests, hardened git reads and document files inside the model root.
check acceptance-fixes-validate.json ./internal/validate -run 'TestAcceptanceRecordNeedsIndependenceAndAFullRevision|TestAcceptanceIndependenceIsAPersons|TestActorNotPersonNamesAgentLoginsAndNewerModels|TestActorKindDecidesWhetherAnActorIsAPerson|TestRiskAcceptanceCountsOnlyWhenItCanBeReliedOn|TestAuthoringRulesListTheRollouts'
check acceptance-fixes-mcp.json ./internal/mcp -run 'TestModelPatchNeverRecordsAnAcceptance|TestModelPatchRefusesAcceptingValuesOnAnyEntity'
check published-composition.json ./internal/composition -run 'TestPublished|TestWorkspaceReplacementSymlinkedDocumentIsConfined|TestWorkspaceReplacementIsLoadedStrictly|TestDependencyDocumentThatCannotBeCheckedIsNotLoaded'
check confinement-model.json ./internal/model -run 'TestDocumentFilesAreReadOnlyInsideTheModel|TestDirMatcherReportsUnreadableMatches'
# REQ-EMG-285 to REQ-EMG-291: the Quint checks of the requirement kinds (issue #36).
check requirement-kinds-quint.json ./internal/export/quint/... ./cmd/engquint/ -run 'Kinds|Invariant|Bounded|Liveness|ForEach|Until|Scope|Relational|Unknown|Default|Deadline|Requirement'
check gitmodel-hardening.json ./internal/gitmodel -run 'TestGitCallsAreHardened|TestExtractTarSkipsGitSegments|TestModelAtRefReadsCommittedBlobs'
# REQ-EMG-246 and REQ-EMG-249: the entries that name a rule are staged, and Bundle reports a rule in rollout at its maturity.
check staged-defers.json ./internal/validate -run 'TestUnscopedDefersNameNoFinding|TestPatternDefersAreStagedAtWarn|TestExactDefersOfDeferrableCodesAreAccepted|TestEnforceNewDefersOnlyExactEntries|TestBundleReportsRulesInRolloutAtTheirMaturity|TestAcceptedTierAndInformationClassDecisionsNeedAcceptedBy|TestEngineRolloutsFollowTheReleaseConvention'
# REQ-EMG-250, REQ-EMG-251 and REQ-EMG-261: the engine's own cue.mod/module.cue passes the stage precondition, sync names
# the checkouts it counts as published without a registry check, and the untagged reason names a release tag at HEAD that
# is not the model version.
check engws-module-sync.json ./internal/engws -run 'TestOwnModuleFilePassesTheStagePrecondition|TestSyncNamesCheckoutsAssumedPublished|TestPlanNamesAReleaseTagThatIsNotTheModelVersion'
# REQ-EMG-252 to REQ-EMG-260: Kani harnesses as proofs, proof-linked trace rows, the run record of engkani record, the
# record checks and the proof quality rules (ADR-EMG-252).
check kani-proofs.json ./internal/codemap ./internal/kani ./internal/codescan ./internal/trace ./cmd/engkani ./internal/mcp -run 'TestScan_ClassifiesKaniHarnessesAsProofs|TestScan_CfgKaniScopeIsTestOnly|TestKaniFacts|TestParseReadsARealCargoKaniRun|TestParseRefusesIncompleteOutput|TestParseReadsTerseOutput|TestSourceHashCoversTheCrateSources|TestCrateDirAndFileModule|TestResultsMergeAndFind|TestResultsRoundTrip|TestRecordWritesOneRowPerHarness|TestRecordInputsAndUsage|TestProof|TestTrace.*Proof|TestFailedProofNamesTheHarness|TestTestsForRequirementListsProofsApart|TestTraceMatrixShowsProofs'
# REQ-EMG-262: the facade LoadBundle attaches the CODE identifier index, so ValidateBundle resolves CODE-* references.
check facade-code-index.json . -run 'TestLoadBundleResolvesCodeReferencesAgainstTheModuleFiles'
# REQ-EMG-161, REQ-EMG-176 and REQ-EMG-188: a stale baseline entry, exemption or state suppression is an error at product
# as at operational (ADR-EMG-263).
check tier-stale-entry.json ./internal/validate -run 'TestHealthTierRowsEndToEnd|TestApplyTierPolicySeverityByTier|TestStateDiscoveryCodesFollowTheirTierRows'
# REQ-EMG-263 to REQ-EMG-274: the process and method documents, their rules, the process imports of the composition,
# the coverage, the projection, the flow version check, the Gemara mapping documents, the MCP tools and the Go API
# (ADR-EMG-264).
check process-documents-model.json ./internal/model -run 'TestLoadProcessModule|TestProcessModuleDocumentsAndSchema|TestDocumentRequiredByModuleKind|TestResolveClause'
check process-documents-validate.json ./internal/validate -run 'TestProcess'
check process-documents-composition.json ./internal/composition -run 'TestProcessImport'
check process-documents-process.json ./internal/process
check process-documents-engws.json ./internal/engws -run 'TestReleaseCheckFlowVersions'
check process-documents-mcp.json ./internal/mcp -run 'TestProcessTool'
check process-documents-root.json . -run 'TestFacadeReexportsEngine'
# REQ-EMG-222 and REQ-EMG-223: enghealth check compares the POA&M defers of the head with the base by the findings they
# name; a defers path is never a folder prefix, and the weakening says that a replaced folder entry named no finding.
check poam-defers-sets.json ./internal/validate ./internal/health ./cmd/enghealth -run 'TestDeferCoversNamesEveryFindingOfTheInnerEntry|TestPoamDefersAreComparedByTheFindingsTheyName|TestCheckComparesPoamDefersByTheFindingsTheyName|TestCheckReportsAFolderReplacedByItsFiles'
# REQ-EMG-275 to REQ-EMG-279: the requirement kind fields, their rules, the invariant and relational cases of
# behavior.requirement_unmodeled, the architecture document, the trace matrix and the MCP tools (ADR-EMG-275).
check requirement-kinds-model.json ./internal/model -run 'TestRequirementLoadsItsKindFields|TestRequirementEvidenceIsAClosedList|TestResolveMachineVariable|TestRequirementDeadlineString'
check requirement-kinds-validate.json ./internal/validate -run 'TestRequirementKind|TestBundleReportsTheRequirementKindRules'
check requirement-kinds-reqlint.json ./internal/reqlint -run 'TestRequirementKindsInTheModeledCheck'
check requirement-kinds-trace.json ./internal/trace -run 'TestTraceRowsCarryTheKindFields'
check requirement-kinds-asciidoc.json ./internal/asciidoc -run 'TestRequirementSectionsShowTheKindFields'
check requirement-kinds-mcp.json ./internal/mcp -run 'TestRequirementsGetReturnsTheKindFields|TestAuthoringContractListsTheKindFields'
# REQ-EMG-292: the data model diagrams of the README generated from the CUE schema; a checked reference marked a
# convention and a schema shape the kind table does not classify fail the internal/datamodel tests.
check datamodel.json ./internal/datamodel -run 'TestReferenceChecksMatchTheValidator|TestEveryShapeIsClassified'
# REQ-EMG-355 to REQ-EMG-359: the enterprise record fields and their references, process step groups and the
# extension document (ADR-EMG-300 and ADR-EMG-302 to ADR-EMG-306).
check ea-fields-model.json ./internal/model -run 'TestEnterpriseRecordFields|TestEnterpriseFieldReferences|TestLoadExtensionDocument|TestExtensionValuesPassThrough'
check ea-fields-validate.json ./internal/validate -run 'TestProcessStepGroups|TestExtensionTargetUnknown|TestExtensionNamespaceDuplicate|TestExtensionRulesAreEnforcedForNewFindings'
check ea-fields-process.json ./internal/process -run 'TestDiffFlowStepGroupsAreMinor'
# REQ-EMG-301 to REQ-EMG-304: the AI decides option of the acceptance checks (ADR-EMG-301).
check ai-decides.json ./internal/validate -run 'TestAIDecides'
# REQ-EMG-310 to REQ-EMG-322: the electronics document, the KiCad readers and checks, the trace rows and the generators
# (ADR-EMG-310): swapped pins, an unknown EM_IF, a missing EM_BLOCK, an overloaded rail, a duplicate I2C address and an
# overvoltage among them.
check electronics-checks.json ./internal/electronics ./cmd/engkicad
check electronics-kicad.json ./internal/kicad
check electronics-validate.json ./internal/validate -run 'TestElectronics|TestPortSignals|TestRailBudget|TestParametricRail|TestPartsAre|TestConstraintsFit'
check electronics-trace.json ./internal/trace -run 'TestInterfaceRow|TestOneSidedInterface|TestNoInterfaceRows'
# REQ-EMG-323 to REQ-EMG-335: the design package (ADR-EMG-323 to ADR-EMG-327): the board file, the DRC report, the
# project net classes, parts and BOM per variant, the release manifest, the power tree and netlist analyses, the
# simulation measure, board mates and the constraint rule items.
check electronics-design.json ./internal/electronics ./internal/kicad ./internal/validate ./cmd/engkicad -run 'TestBoard|TestFootprint|TestDRC|TestProject|TestBOM|TestNormalized|TestNetlist|TestSimulation|TestConstraint|TestRelease|TestPower|TestPartLifecycle|TestElectronics|TestPartsAre|TestRun'
# REQ-EMG-336 to REQ-EMG-338: the generated hardware contract (ADR-EMG-328): the ENGMODEL-GENERATED marker and the
# contract that never implements an interface, the data objects of the hardware interfaces, and the C, Go, TypeScript,
# Python and SystemVerilog generators with the scanner reading their markers and the rules of each board.
check electronics-contract.json ./internal/trace ./internal/electronics ./internal/codemap ./internal/validate ./cmd/engkicad -run 'TestAGeneratedContract|TestADataObject|TestCodeNaming|TestAForeign|TestInterfaceRow|TestOneSidedInterface|TestNoInterfaceRows|TestGenerators|TestTheScannerReads|TestGeneratedFilesCompile|TestABoardRules|TestKicadRules|TestRust|TestLanguageGenerators|TestRulesWrites|TestGeneratorsWriteAndCheck|TestContractDeclarationsTakeMarkers|TestHardwareViewsAndEndpointValidation'
# REQ-EMG-339 to REQ-EMG-343: the board simulators (ADR-EMG-329 to ADR-EMG-331): the schema and references, the
# ENGMODEL-SIMULATES markers and the unknown or missing ones, the boards without a simulator and the uncovered parts
# the firmware sees by tier, the pinned tool and configuration of an external simulator, and the trace rows.
check board-simulators.json ./internal/electronics ./internal/codescan ./internal/validate ./internal/trace ./cmd/engkicad -run 'TestSimulator|TestABoardWithoutASimulator|TestAFirmwareVisiblePart|TestAnICOnASignalNet|TestARailOrUnconnectedNet|TestAnI2CAddress|TestAnExternalSimulatorWithoutATool|TestAnUnpinned|TestAMissingConfiguration|TestAnUnknownMarker|TestAnInProjectSimulator|TestNoSimulator|TestParseSimulates|TestCodeItemsCarryTheSimulators|TestCheckReportsTheSimulatorFindings'
# REQ-EMG-329 and REQ-EMG-330: the model records of the release manifest, format engkicad-release/2 (ADR-EMG-324, R5).
check release-manifest-v2.json ./internal/electronics -run 'TestRelease|TestRecordHashesArePinned|TestModelRecordsNameTheBOMParts|TestAnUnhashableRecordStopsTheRelease'
# REQ-EMG-330: a rerun removes only paths inside the release folder, through an os.Root of it (ADR-EMG-324). The
# symlink tests need a host with symlinks (they skip elsewhere).
check release-paths.json ./internal/electronics -run 'TestAPlantedManifestWithAPathOutsideIsRefused|TestTheRemovalStaysInsideTheReleaseFolder|TestTheSwapOpensTheReleaseFolderThroughTheModelFolder|TestRelease|TestAFailedRelease|TestAFailedSwapLeavesNoStagingFolder'
# REQ-EMG-047, REQ-EMG-068 and REQ-EMG-080: no public CUE registry by default, an unset CUE_REGISTRY resolves as none.
# The resolver mutations run only tests that resolve without fetching or with a cancelled context, so a mutation that
# brings the public registry back never reaches it.
check cue-registry-default.json ./internal/composition -run 'TestAnUnsetCUERegistryResolvesToNoRegistry|TestWithNoPublicDefault'
check cue-registry-hint.json ./internal/composition -run 'TestAFetchWithoutCUERegistrySaysHowToSetOne|TestTheFetchHintIsOnlyForAMissingRegistry'
check cue-registry-stage.json ./internal/engws -run 'TestStageEnv|TestPublicationCheckUsesNoPublicDefault'
# REQ-EMG-080: stage --serve refuses a file: or inline: CUE_REGISTRY configuration.
check stage-registry-config.json ./internal/engws -run 'TestStageServeRefusesARegistryConfiguration'
# REQ-EMG-064: the module cache with no registry (reused in check and write mode, refresh and regeneration fail).
check module-cache-no-registry.json ./internal/composition -run 'TestModuleCacheWithoutARegistry'
# REQ-EMG-330: the release writes no manifest larger than the release checks read.
check release-manifest-size.json ./internal/electronics -run 'TestTheReleaseRefusesAManifestTooLargeToRead'
# REQ-EMG-361: the reference designators of a block (ADR-EMG-333): the duplicate keyed by board, the connector and
# board filters of designator_unused, the port rule only on a board whose blocks state designators and its tier row,
# the schematic check of the scanned board and the board of a port without one.
check block-designators.json ./internal/validate ./internal/electronics ./internal/model -run 'Designator|PortConnector|ConnectorDesignator|PortResolves|PortBlock'
# REQ-EMG-362: the ways out of a flow step and their condition through the schema, the loader and the Go API.
check flow-ways.json ./internal/model . -run 'FlowStepWays|FlowWay|UnitPlacementsAndFlowWays'
# REQ-EMG-367: the condition of each way as the label of its edge in a flow view.
check flow-view-labels.json ./internal/render/mermaid -run 'RenderFlowLabels'
# REQ-EMG-363: the condition checks of a fork (single way, duplicate, partial).
check flow-conditions.json ./internal/validate -run 'FlowCondition'
# REQ-EMG-364: the stack layer, continuum tier and carriedBy values and the hardware layer checks.
check layers.json ./internal/validate ./internal/model -run 'Deployment|ContinuumTiers|StackLayerRanks|ArchitectureDocument'
# REQ-EMG-365: the placement of each unit per variant with its source, a composed product's units included, on a
# loaded composing project through the facade too.
check placements.json . ./internal/model ./internal/composition ./internal/integration -run 'Placement|DefaultVariant|PlacesComposed|UnplacedUnit|UnitPlacements|ArchitectureDocument|ComposingProject'
# REQ-EMG-366: the placement and variant checks, the alias:: entries left to the composition.
check placement-checks.json ./internal/validate ./internal/composition ./internal/integration -run 'Deployment|UnpublishedPlacement|TransitionOnAnUnpublished|ComposingProject'
# REQ-EMG-368: the raises of a flow step through the schema, the loader, the encoders and the composition.
check flow-raises.json ./internal/model ./internal/composition -run 'Raises|ComposedRaises'
# REQ-EMG-369 to REQ-EMG-371: the unknown, unhandled and unreached checks, their rollout and the alias:: entries left to
# the composition.
check raises-checks.json ./internal/validate ./internal/composition -run 'Raise|TransitionNoStep|ImportedFlows|ComposedRaises|EveryNewRule'
# REQ-EMG-372 and REQ-EMG-373: the replay of the machines along a path and the path of the ways chosen at the forks,
# through the facade too.
check flow-replay.json . ./internal/model -run 'ReplayFlow|FlowPath'
# REQ-EMG-374 and REQ-EMG-378: the datasheet records and value sources through the schema, the loader and the
# helper of the facade.
check datasheet-model.json ./internal/model . -run 'PartReads|ValueGroups|PartDatasheet|ValueSourceSchema|PartValueSources'
# REQ-EMG-374 to REQ-EMG-380: the references, the datasheet rules and their rollout.
check datasheet-checks.json ./internal/validate -run 'ValueSourceNames|PartWithLimits|ValueOfAPart|PartOutside|AIExtracted|OnlyAPerson|DatasheetRules|EveryNewRule'
# REQ-EMG-377: the Datasheet property of a KiCad symbol against its part's record.
check datasheet-kicad.json ./internal/electronics -run 'SymbolDatasheet|SymbolWithoutEMPart|LocalDatasheet'
# REQ-EMG-381: model.patch never writes a verification.
check datasheet-patch.json ./internal/mcp -run 'TestModelPatchNeverRecordsAVerification'
# REQ-EMG-390 to REQ-EMG-400: the qualification document (ADR-EMG-338), its references, part fields, checks and matrix.
check qualification.json ./internal/validate -run '^Test(TheQualification|Qualification|PartTemperature|TheHotEnd|AnItemIs|ARewritten|AnAccepted|ARequirementWith|ACondition|APartNotApproved|APartFrom|EvidenceAbove|EvidenceClassNeeds|APartExport|AProductExport|AResultNeeds|TheMatrixProposals|AnItemTakes|ReleaseManifestDigest|ThePartBoard)'
check qualification-facade.json . -run 'TestQualificationMatrixOfTheFacade'
exit $status
