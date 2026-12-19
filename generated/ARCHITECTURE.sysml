// Generated deterministic SysML v2 project source.
// Syntax is validated against SysML 2.0 / KerML 1.0 with the pinned 2026-04 Pilot Implementation.
package 'engineering-model-go' {
    private import ScalarValues::*;

    private metadata def EngineeringElement {
        attribute sourceId : String;
        attribute conceptKind : String;
    }

    private metadata def EngineeringRelationship :> EngineeringElement {
        attribute relationshipKind : String;
    }

    private metadata def EngineeringProject :> EngineeringElement;

    private item def EngineeringItem;
    private part def EngineeringPart;
    private port def EngineeringPort;
    private action def EngineeringAction;
    private action def EngineeringEvent;
    private state def EngineeringState;
    private requirement def EngineeringRequirement;
    private concern def EngineeringConcern;
    private constraint def EngineeringConstraint;
    private calc def EngineeringCalculation;
    private analysis def EngineeringAnalysis;
    private verification def EngineeringVerification;
    private use case def EngineeringUseCase;
    private view def EngineeringView;
    private viewpoint def EngineeringViewpoint;
    private occurrence def EngineeringOccurrence;

    @EngineeringProject {
        sourceId = "engineering-model-go";
        conceptKind = "engineering_model";
    }
    attribute 'engineeringModelInterchange';

    @EngineeringElement {
        sourceId = "ACT-AI-AGENT";
        conceptKind = "stakeholder_definition";
    }
    item def 'ACT-AI-AGENT';

    @EngineeringElement {
        sourceId = "ACT-ARCHITECTURE-AUTHOR";
        conceptKind = "stakeholder_definition";
    }
    item def 'ACT-ARCHITECTURE-AUTHOR';

    @EngineeringElement {
        sourceId = "ACT-CI-PIPELINE";
        conceptKind = "stakeholder_definition";
    }
    item def 'ACT-CI-PIPELINE';

    @EngineeringElement {
        sourceId = "ACT-COMPLIANCE-ENGINEER";
        conceptKind = "stakeholder_definition";
    }
    item def 'ACT-COMPLIANCE-ENGINEER';

    @EngineeringElement {
        sourceId = "ACT-GO-CONSUMER";
        conceptKind = "stakeholder_definition";
    }
    item def 'ACT-GO-CONSUMER';

    @EngineeringElement {
        sourceId = "ACT-IMPLEMENTATION-ENGINEER";
        conceptKind = "stakeholder_definition";
    }
    item def 'ACT-IMPLEMENTATION-ENGINEER';

    @EngineeringElement {
        sourceId = "ADR-EMG-001";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-001';

    @EngineeringElement {
        sourceId = "ADR-EMG-002";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-002';

    @EngineeringElement {
        sourceId = "ADR-EMG-003";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-003';

    @EngineeringElement {
        sourceId = "ADR-EMG-004";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-004';

    @EngineeringElement {
        sourceId = "ADR-EMG-005";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-005';

    @EngineeringElement {
        sourceId = "ADR-EMG-006";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-006';

    @EngineeringElement {
        sourceId = "ADR-EMG-007";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-007';

    @EngineeringElement {
        sourceId = "ADR-EMG-008";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-008';

    @EngineeringElement {
        sourceId = "ADR-EMG-009";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-009';

    @EngineeringElement {
        sourceId = "ADR-EMG-010";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-010';

    @EngineeringElement {
        sourceId = "ADR-EMG-011";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-011';

    @EngineeringElement {
        sourceId = "ADR-EMG-012";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-012';

    @EngineeringElement {
        sourceId = "ADR-EMG-013";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-013';

    @EngineeringElement {
        sourceId = "ADR-EMG-014";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-014';

    @EngineeringElement {
        sourceId = "ADR-EMG-015";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-015';

    @EngineeringElement {
        sourceId = "ADR-EMG-016";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-016';

    @EngineeringElement {
        sourceId = "ADR-EMG-017";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-017';

    @EngineeringElement {
        sourceId = "ADR-EMG-018";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-018';

    @EngineeringElement {
        sourceId = "ADR-EMG-019";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-019';

    @EngineeringElement {
        sourceId = "ADR-EMG-020";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-020';

    @EngineeringElement {
        sourceId = "ADR-EMG-021";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-021';

    @EngineeringElement {
        sourceId = "ADR-EMG-022";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-022';

    @EngineeringElement {
        sourceId = "ADR-EMG-023";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-023';

    @EngineeringElement {
        sourceId = "ADR-EMG-024";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-024';

    @EngineeringElement {
        sourceId = "ADR-EMG-025";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-025';

    @EngineeringElement {
        sourceId = "ADR-EMG-026";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-026';

    @EngineeringElement {
        sourceId = "ADR-EMG-027";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-027';

    @EngineeringElement {
        sourceId = "ADR-EMG-028";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-028';

    @EngineeringElement {
        sourceId = "ADR-EMG-029";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-029';

    @EngineeringElement {
        sourceId = "ADR-EMG-030";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-030';

    @EngineeringElement {
        sourceId = "ADR-EMG-031";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-031';

    @EngineeringElement {
        sourceId = "ADR-EMG-032";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-032';

    @EngineeringElement {
        sourceId = "ADR-EMG-033";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-033';

    @EngineeringElement {
        sourceId = "ADR-EMG-034";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-034';

    @EngineeringElement {
        sourceId = "ADR-EMG-035";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-035';

    @EngineeringElement {
        sourceId = "ADR-EMG-036";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-036';

    @EngineeringElement {
        sourceId = "ADR-EMG-037";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-037';

    @EngineeringElement {
        sourceId = "ADR-EMG-038";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-038';

    @EngineeringElement {
        sourceId = "ADR-EMG-039";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-039';

    @EngineeringElement {
        sourceId = "ADR-EMG-040";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-040';

    @EngineeringElement {
        sourceId = "ADR-EMG-041";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-041';

    @EngineeringElement {
        sourceId = "ADR-EMG-042";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-042';

    @EngineeringElement {
        sourceId = "ADR-EMG-043";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-043';

    @EngineeringElement {
        sourceId = "ADR-EMG-044";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-044';

    @EngineeringElement {
        sourceId = "ADR-EMG-045";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-045';

    @EngineeringElement {
        sourceId = "ADR-EMG-046";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-046';

    @EngineeringElement {
        sourceId = "ADR-EMG-047";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-047';

    @EngineeringElement {
        sourceId = "ADR-EMG-048";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-048';

    @EngineeringElement {
        sourceId = "ADR-EMG-049";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-049';

    @EngineeringElement {
        sourceId = "ADR-EMG-050";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-050';

    @EngineeringElement {
        sourceId = "ADR-EMG-051";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-051';

    @EngineeringElement {
        sourceId = "ADR-EMG-052";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-052';

    @EngineeringElement {
        sourceId = "ADR-EMG-053";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-053';

    @EngineeringElement {
        sourceId = "ADR-EMG-054";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-054';

    @EngineeringElement {
        sourceId = "ADR-EMG-055";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-055';

    @EngineeringElement {
        sourceId = "ADR-EMG-056";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-056';

    @EngineeringElement {
        sourceId = "ADR-EMG-057";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-057';

    @EngineeringElement {
        sourceId = "ADR-EMG-058";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-058';

    @EngineeringElement {
        sourceId = "ADR-EMG-059";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-059';

    @EngineeringElement {
        sourceId = "ADR-EMG-060";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-060';

    @EngineeringElement {
        sourceId = "ADR-EMG-061";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-061';

    @EngineeringElement {
        sourceId = "ADR-EMG-062";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-062';

    @EngineeringElement {
        sourceId = "ADR-EMG-063";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-063';

    @EngineeringElement {
        sourceId = "ADR-EMG-064";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-064';

    @EngineeringElement {
        sourceId = "ADR-EMG-065";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-065';

    @EngineeringElement {
        sourceId = "ADR-EMG-066";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-066';

    @EngineeringElement {
        sourceId = "ADR-EMG-067";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-067';

    @EngineeringElement {
        sourceId = "ADR-EMG-068";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-068';

    @EngineeringElement {
        sourceId = "ADR-EMG-069";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-069';

    @EngineeringElement {
        sourceId = "ADR-EMG-070";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-070';

    @EngineeringElement {
        sourceId = "ADR-EMG-071";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-071';

    @EngineeringElement {
        sourceId = "ADR-EMG-072";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-072';

    @EngineeringElement {
        sourceId = "ADR-EMG-073";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-073';

    @EngineeringElement {
        sourceId = "ADR-EMG-074";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-074';

    @EngineeringElement {
        sourceId = "ADR-EMG-075";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-075';

    @EngineeringElement {
        sourceId = "ADR-EMG-076";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-076';

    @EngineeringElement {
        sourceId = "ADR-EMG-077";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-077';

    @EngineeringElement {
        sourceId = "ADR-EMG-078";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-078';

    @EngineeringElement {
        sourceId = "ADR-EMG-079";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-079';

    @EngineeringElement {
        sourceId = "ADR-EMG-080";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-080';

    @EngineeringElement {
        sourceId = "ADR-EMG-081";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-081';

    @EngineeringElement {
        sourceId = "ADR-EMG-082";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-082';

    @EngineeringElement {
        sourceId = "ADR-EMG-083";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-083';

    @EngineeringElement {
        sourceId = "ADR-EMG-084";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-084';

    @EngineeringElement {
        sourceId = "ADR-EMG-085";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-085';

    @EngineeringElement {
        sourceId = "ADR-EMG-086";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-086';

    @EngineeringElement {
        sourceId = "ADR-EMG-087";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-087';

    @EngineeringElement {
        sourceId = "ADR-EMG-088";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-088';

    @EngineeringElement {
        sourceId = "ADR-EMG-095";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-095';

    @EngineeringElement {
        sourceId = "ADR-EMG-212";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-212';

    @EngineeringElement {
        sourceId = "ADR-EMG-218";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-218';

    @EngineeringElement {
        sourceId = "ADR-EMG-230";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-230';

    @EngineeringElement {
        sourceId = "ADR-EMG-238";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-238';

    @EngineeringElement {
        sourceId = "ADR-EMG-252";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-252';

    @EngineeringElement {
        sourceId = "ADR-EMG-261";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-261';

    @EngineeringElement {
        sourceId = "ADR-EMG-263";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-263';

    @EngineeringElement {
        sourceId = "ADR-EMG-264";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-264';

    @EngineeringElement {
        sourceId = "ADR-EMG-275";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-275';

    @EngineeringElement {
        sourceId = "ADR-EMG-293";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-293';

    @EngineeringElement {
        sourceId = "ADR-EMG-294";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-294';

    @EngineeringElement {
        sourceId = "ADR-EMG-295";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-295';

    @EngineeringElement {
        sourceId = "ADR-EMG-296";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-296';

    @EngineeringElement {
        sourceId = "ADR-EMG-297";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-297';

    @EngineeringElement {
        sourceId = "ADR-EMG-298";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-298';

    @EngineeringElement {
        sourceId = "ADR-EMG-299";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-299';

    @EngineeringElement {
        sourceId = "ADR-EMG-300";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-300';

    @EngineeringElement {
        sourceId = "ADR-EMG-301";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-301';

    @EngineeringElement {
        sourceId = "ADR-EMG-302";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-302';

    @EngineeringElement {
        sourceId = "ADR-EMG-303";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-303';

    @EngineeringElement {
        sourceId = "ADR-EMG-304";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-304';

    @EngineeringElement {
        sourceId = "ADR-EMG-305";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-305';

    @EngineeringElement {
        sourceId = "ADR-EMG-306";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-306';

    @EngineeringElement {
        sourceId = "ADR-EMG-310";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-310';

    @EngineeringElement {
        sourceId = "ADR-EMG-323";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-323';

    @EngineeringElement {
        sourceId = "ADR-EMG-324";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-324';

    @EngineeringElement {
        sourceId = "ADR-EMG-325";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-325';

    @EngineeringElement {
        sourceId = "ADR-EMG-326";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-326';

    @EngineeringElement {
        sourceId = "ADR-EMG-327";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-327';

    @EngineeringElement {
        sourceId = "ADR-EMG-328";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-328';

    @EngineeringElement {
        sourceId = "ADR-EMG-329";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-329';

    @EngineeringElement {
        sourceId = "ADR-EMG-330";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-330';

    @EngineeringElement {
        sourceId = "ADR-EMG-331";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-331';

    @EngineeringElement {
        sourceId = "ADR-EMG-332";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-332';

    @EngineeringElement {
        sourceId = "ADR-EMG-333";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-333';

    @EngineeringElement {
        sourceId = "ADR-EMG-334";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-334';

    @EngineeringElement {
        sourceId = "ADR-EMG-335";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-335';

    @EngineeringElement {
        sourceId = "ADR-EMG-336";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-336';

    @EngineeringElement {
        sourceId = "ADR-EMG-337";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-337';

    @EngineeringElement {
        sourceId = "ADR-EMG-338";
        conceptKind = "engineering_extension";
    }
    attribute 'ADR-EMG-338';

    @EngineeringElement {
        sourceId = "AV-COMPOSED-MODEL-CONTENT";
        conceptKind = "engineering_extension";
    }
    attribute 'AV-COMPOSED-MODEL-CONTENT';

    @EngineeringElement {
        sourceId = "AV-FALSE-ACCEPTANCE-CLAIM";
        conceptKind = "engineering_extension";
    }
    attribute 'AV-FALSE-ACCEPTANCE-CLAIM';

    @EngineeringElement {
        sourceId = "AV-MALFORMED-MODEL-INPUT";
        conceptKind = "engineering_extension";
    }
    attribute 'AV-MALFORMED-MODEL-INPUT';

    @EngineeringElement {
        sourceId = "AV-PATH-TRAVERSAL-IN-MCP";
        conceptKind = "engineering_extension";
    }
    attribute 'AV-PATH-TRAVERSAL-IN-MCP';

    @EngineeringElement {
        sourceId = "AV-REGISTRY-MODULE-REQUEST";
        conceptKind = "engineering_extension";
    }
    attribute 'AV-REGISTRY-MODULE-REQUEST';

    @EngineeringElement {
        sourceId = "AV-SCHEMA-SUPPLY-CHAIN-TAMPER";
        conceptKind = "engineering_extension";
    }
    attribute 'AV-SCHEMA-SUPPLY-CHAIN-TAMPER';

    @EngineeringElement {
        sourceId = "AV-TRACEABILITY-GAP-DRIFT";
        conceptKind = "engineering_extension";
    }
    attribute 'AV-TRACEABILITY-GAP-DRIFT';

    @EngineeringElement {
        sourceId = "AV-UNTRUSTED-CHECKOUT-CONTENT";
        conceptKind = "engineering_extension";
    }
    attribute 'AV-UNTRUSTED-CHECKOUT-CONTENT';

    @EngineeringElement {
        sourceId = "CAP-EMG-AIRBORNE-ASSURANCE";
        conceptKind = "port_usage";
    }
    port 'CAP-EMG-AIRBORNE-ASSURANCE' : 'EngineeringPort' {
        out port 'provided_EngineeringPort' : 'EngineeringPort';
    }

    @EngineeringElement {
        sourceId = "CAP-EMG-ARCHITECTURE-INTERCHANGE";
        conceptKind = "port_usage";
    }
    port 'CAP-EMG-ARCHITECTURE-INTERCHANGE' : 'EngineeringPort' {
        out port 'provided_EngineeringPort' : 'EngineeringPort';
    }

    @EngineeringElement {
        sourceId = "CAP-EMG-CODE-HEALTH";
        conceptKind = "port_usage";
    }
    port 'CAP-EMG-CODE-HEALTH' : 'EngineeringPort' {
        out port 'provided_EngineeringPort' : 'EngineeringPort';
    }

    @EngineeringElement {
        sourceId = "CAP-EMG-COMPLIANCE-EXPORT";
        conceptKind = "port_usage";
    }
    port 'CAP-EMG-COMPLIANCE-EXPORT' : 'EngineeringPort' {
        out port 'provided_EngineeringPort' : 'EngineeringPort';
    }

    @EngineeringElement {
        sourceId = "CAP-EMG-ELECTRONICS";
        conceptKind = "port_usage";
    }
    port 'CAP-EMG-ELECTRONICS' : 'EngineeringPort' {
        out port 'provided_EngineeringPort' : 'EngineeringPort';
    }

    @EngineeringElement {
        sourceId = "CAP-EMG-FORMAL-BEHAVIOR";
        conceptKind = "port_usage";
    }
    port 'CAP-EMG-FORMAL-BEHAVIOR' : 'EngineeringPort' {
        out port 'provided_EngineeringPort' : 'EngineeringPort';
    }

    @EngineeringElement {
        sourceId = "CAP-EMG-GENERATION-PIPELINE";
        conceptKind = "port_usage";
    }
    port 'CAP-EMG-GENERATION-PIPELINE' : 'EngineeringPort' {
        out port 'provided_EngineeringPort' : 'EngineeringPort';
    }

    @EngineeringElement {
        sourceId = "CAP-EMG-GO-API";
        conceptKind = "port_usage";
    }
    port 'CAP-EMG-GO-API' : 'EngineeringPort' {
        out port 'provided_EngineeringPort' : 'EngineeringPort';
    }

    @EngineeringElement {
        sourceId = "CAP-EMG-LIFECYCLE-POLICY";
        conceptKind = "port_usage";
    }
    port 'CAP-EMG-LIFECYCLE-POLICY' : 'EngineeringPort' {
        out port 'provided_EngineeringPort' : 'EngineeringPort';
    }

    @EngineeringElement {
        sourceId = "CAP-EMG-MCP-INTEGRATION";
        conceptKind = "port_usage";
    }
    port 'CAP-EMG-MCP-INTEGRATION' : 'EngineeringPort' {
        out port 'provided_EngineeringPort' : 'EngineeringPort';
    }

    @EngineeringElement {
        sourceId = "CAP-EMG-MODEL-AUTHORING";
        conceptKind = "port_usage";
    }
    port 'CAP-EMG-MODEL-AUTHORING' : 'EngineeringPort' {
        out port 'provided_EngineeringPort' : 'EngineeringPort';
    }

    @EngineeringElement {
        sourceId = "CAP-EMG-MODEL-CHANGE";
        conceptKind = "port_usage";
    }
    port 'CAP-EMG-MODEL-CHANGE' : 'EngineeringPort' {
        out port 'provided_EngineeringPort' : 'EngineeringPort';
    }

    @EngineeringElement {
        sourceId = "CAP-EMG-MODEL-VALIDATION";
        conceptKind = "port_usage";
    }
    port 'CAP-EMG-MODEL-VALIDATION' : 'EngineeringPort' {
        out port 'provided_EngineeringPort' : 'EngineeringPort';
    }

    @EngineeringElement {
        sourceId = "CAP-EMG-PUBLICATION";
        conceptKind = "port_usage";
    }
    port 'CAP-EMG-PUBLICATION' : 'EngineeringPort' {
        out port 'provided_EngineeringPort' : 'EngineeringPort';
    }

    @EngineeringElement {
        sourceId = "CAP-EMG-REQUIREMENT-LINKS";
        conceptKind = "port_usage";
    }
    port 'CAP-EMG-REQUIREMENT-LINKS' : 'EngineeringPort' {
        out port 'provided_EngineeringPort' : 'EngineeringPort';
    }

    @EngineeringElement {
        sourceId = "CAP-EMG-SYSTEM-COMPOSITION";
        conceptKind = "port_usage";
    }
    port 'CAP-EMG-SYSTEM-COMPOSITION' : 'EngineeringPort' {
        out port 'provided_EngineeringPort' : 'EngineeringPort';
    }

    @EngineeringElement {
        sourceId = "CAP-EMG-TRACEABILITY";
        conceptKind = "port_usage";
    }
    port 'CAP-EMG-TRACEABILITY' : 'EngineeringPort' {
        out port 'provided_EngineeringPort' : 'EngineeringPort';
    }

    @EngineeringElement {
        sourceId = "CONCERN-01977FA76B0309BF";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-01977FA76B0309BF' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Enforces stable requirement IDs and deterministic formatting for downstream verification.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-0366C3C85D858975";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-0366C3C85D858975' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Validation and Analysis ships as shared libraries consumed by CLIs and server workflows.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-04442EEA31C1C4DF";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-04442EEA31C1C4DF' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Carries control references and evidence links into SSP outputs.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-0506ACEF4E9ABB05";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-0506ACEF4E9ABB05' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Publishes compliance-focused output for security and audit consumers.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-07DB81073C700137";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-07DB81073C700137' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Emits the TRACE-MATRIX.json (and CSV) linking each requirement to its code, verification, and delegated subsystem requirement.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-089E3AC120FE1893";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-089E3AC120FE1893' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Artifact Generation validates output schema boundaries before publishing external artifacts.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-08AAD9C60465E84F";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-08AAD9C60465E84F' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Traceability and Compliance components execute in export pipelines and are validated against external toolchains.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-08B9F386F9288C13";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-08B9F386F9288C13' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Coordinates generation and validation command workflows from repo entrypoints.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-09CD776C17FF5B81";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-09CD776C17FF5B81' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Infers runtime/code/verification evidence to connect authored intent with implementation reality.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-0A77A81F6752123F";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-0A77A81F6752123F' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Processes initialize/list/call JSON-RPC messages and returns structured payloads, including a compact machine-readable model authoring contract.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-0DEBD211D2FC822D";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-0DEBD211D2FC822D' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Executed via enggemara and exposed through the MCP gemara tools.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-0EA69A2A4BE53F42";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-0EA69A2A4BE53F42' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Preserves requirement and evidence identifiers in generated docs.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-105387A0CFFCA782";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-105387A0CFFCA782' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Enforces strict schemas, panic containment, and repo-root path constraints.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-13F2D5F9F84445F0";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-13F2D5F9F84445F0' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Runs as stdio server executable in local and automated agent environments.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-142669CFE2436DE8";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-142669CFE2436DE8' : EngineeringConcern {
        attribute 'narrative' : 'String' = "MCP Integration exposes model-aware APIs for AI agents with explicit tool contracts.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-15D44AEB8E091287";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-15D44AEB8E091287' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Delivers filtered entities and mappings to documentation and exports.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-163CFB0978233072";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-163CFB0978233072' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Serves as canonical requirement export for trace-chain continuity.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-173C63DA82FA5829";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-173C63DA82FA5829' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Builds templated DSL artifacts validated by external Structurizr tooling.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-177A25E0D08C7D51";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-177A25E0D08C7D51' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Integrates projections and design narratives into publication templates.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-1B60BEFFAAF23E0C";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-1B60BEFFAAF23E0C' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Reports cycle, path-boundary, source-conflict, module-fetch, module-identity, missing-ref, clone-failed, and unsatisfied-require diagnostics for every subsystem reference.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-1B935DC75A64C74E";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-1B935DC75A64C74E' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Preserves architecture IDs across DSL elements for cross-tool alignment.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-20CB06FB1709DC43";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-20CB06FB1709DC43' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Artifact Generation runs in local and CI contexts with deterministic output expectations.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-235F316B72F3BD77";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-235F316B72F3BD77' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Protects export integrity through strict schema validation and deterministic mapping.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-23EFD3A5887876D6";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-23EFD3A5887876D6' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Carries every standards mapping of a step or a method binding to its clause, with relation, evidence and confirmation, into the coverage and the Gemara mapping documents.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-2411EACA9C708935";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-2411EACA9C708935' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Exports requirements and model metadata for formal traceability processing.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-2585C9B87C1B534C";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-2585C9B87C1B534C' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Protects trace integrity by surfacing missing or inconsistent requirement coverage.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-25CBAE08A74BA41F";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-25CBAE08A74BA41F' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Preserves stable Engineering Model identifiers and emits executable coverage evidence for every mapped concept.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-26030AD817860C52";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-26030AD817860C52' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Applies validation gates before producing or publishing artifacts.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-27A48F024367AA32";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-27A48F024367AA32' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Connects user/CI invocation context to loader, validator, and exporter units.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-285B482F4C79A2D9";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-285B482F4C79A2D9' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Validation and Analysis exchanges diagnostics and inferred evidence with generation and MCP surfaces.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-28D29DABA7EFDD09";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-28D29DABA7EFDD09' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Model Authoring coordinates loading and command entrypoints so downstream generation and validation receive normalized inputs.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-28F91C61EFA69224";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-28F91C61EFA69224' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Forces the TypeScript backend, runs offline against pre-provisioned pinned tools and treats a result whose module hash no longer matches as no evidence.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-2C35A8581846968E";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-2C35A8581846968E' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Runs through enghealth locally and in CI against a base revision of the same repository, with per-file results cached by content hash under .engmod/cache/health.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-2C5C3496BD19AD07";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-2C5C3496BD19AD07' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Projects architecture graphs for view-specific rendering and analysis.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-2CA42F12F38BAD1E";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-2CA42F12F38BAD1E' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Converts TRLC-LINKS (requirement) and ENGMODEL-LINKS (model element) markers into stable evidence relationships, existence-checked and scoped to the owning model.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-33D4D7D52CB8AC91";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-33D4D7D52CB8AC91' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Resolves a parent model's downward subsystem references into a federated system-of-systems from local paths, workspace replacements, or exact-version CUE modules in OCI registries.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-34035127581BDF3F";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-34035127581BDF3F' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Joins functions to functional units by the owner marker and to requirements by the TRLC-LINKS of marker-linked symbols, and explains each score by the deductions that produced it.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-35D214BFC1C7AC51";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-35D214BFC1C7AC51' : EngineeringConcern {
        attribute 'narrative' : 'String' = "MCP Integration enforces strict argument validation and repository path boundaries.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-3729090B431FBA25";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-3729090B431FBA25' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Reads the electronics document, the .kicad_sch files, the XML netlist, the .kicad_pcb, the .kicad_pro, the DRC report and the BOM exports, reports through engkicad check, the model validation and the trace, writes the .kicad_dru and the generated constants, the normalized BOM (engkicad bom) and the design package with its manifest (engkicad release).";
    }

    @EngineeringElement {
        sourceId = "CONCERN-389BEC41BA15BDB7";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-389BEC41BA15BDB7' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Preserves stable ID fidelity from source YAML through runtime structures.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-38E7420746BF4151";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-38E7420746BF4151' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Maintains link continuity across architecture, security, and traceability projections.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-39168423392BE2D9";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-39168423392BE2D9' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Model Authoring enforces input sanity and reference consistency to reduce malformed model ingestion risk.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-3A494D6D4BA9FD2C";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-3A494D6D4BA9FD2C' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Accepts versioned stable-ID operations and returns deterministic summaries plus structured diagnostics.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-3D525685CE5C2E8F";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-3D525685CE5C2E8F' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Applies NAF 4.1 stakeholder, concern, and viewpoint metadata to canonical model views without creating duplicate capability, service, logical, or resource concepts.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-409CC41D48626189";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-409CC41D48626189' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Runs through engnaf locally and in CI using the same YAML and CUE validated model as every other exporter.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-41A3E94A4F1CB69F";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-41A3E94A4F1CB69F' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Provides a typed mutation boundary for authored model documents without duplicating model validation semantics.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-43D291070FAB5A5D";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-43D291070FAB5A5D' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Rejects unsupported framework versions, unknown viewpoint codes, and dangling stakeholder, concern, actor, or model-view references.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-4A2CC8A9FCAECB1D";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-4A2CC8A9FCAECB1D' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Runs via engstruct in local and CI validation pipelines.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-4A62FF7A0E6B239D";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-4A62FF7A0E6B239D' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Shipped as command binaries under cmd for task-specific execution.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-4C140E647D87D9E6";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-4C140E647D87D9E6' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Runs through engquint locally and in CI; generated modules are committed and the Quint toolchain is provisioned before the run, never downloaded at run time.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-4CCD4C19DCAD213E";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-4CCD4C19DCAD213E' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Rejects unknown, duplicate, and lossy mappings before publishing an artifact with a conformance claim.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-4E12094062BF39C7";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-4E12094062BF39C7' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Preserves canonical IDs from each referenced Engmod view in the generated NAF architecture product.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-4F1C2EBFEDA501E3";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-4F1C2EBFEDA501E3' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Composes the process and method documents of a module and its dependencies into one process projection with canonical references, the coverage of each standard and the Gemara mapping documents of the standards mappings.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-4F39967A4B790744";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-4F39967A4B790744' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Parses KiCad files as data inside the model folder only, refuses symlinks, bounds the file size, the sheet count and depth, the nesting and the node count, and writes generated files only inside the model folder.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-574438AB9322928F";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-574438AB9322928F' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Produces requirement-to-test visibility and coverage diagnostics.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-57620ED86CC1CE30";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-57620ED86CC1CE30' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Validation and Analysis defends against ambiguous references and stale traces through strict checks.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-58F002725094037D";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-58F002725094037D' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Materializes parent-to-subsystem requirement delegation and the consolidated traceability matrix without modifying subsystem models.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-596F9BA5D7EAAE16";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-596F9BA5D7EAAE16' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Generates deterministic architecture products organized by official NAF 4.1 viewpoint codes.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-5A37A41BC54764F3";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-5A37A41BC54764F3' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Enforces correctness of IDs, mappings, and cross-reference relationships.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-5A4F3597567E4AC2";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-5A4F3597567E4AC2' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Limits inference scope to trusted repo paths and evidence formats.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-5C8CD05C84E29105";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-5C8CD05C84E29105' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Converts modeled security content into Threat Dragon and Open OTM artifacts.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-5FC15735786048F9";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-5FC15735786048F9' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Executed via engdragon with schema validation scripts in CI.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-5FC4DD345C8CFFEC";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-5FC4DD345C8CFFEC' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Makes maintainability debt visible per function, file, functional unit and requirement with our own explainable score, reports findings with the severity of the tier (errors at product and operational), blocks regressions, and lets a committed baseline or a waiver with an accepted decision carry existing debt.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-636DA8CDB9D1B586";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-636DA8CDB9D1B586' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Resolves standard SysML and KerML concepts through one mapping registry and exposes engineering-specific concepts as typed extensions.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-662616CC084987A1";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-662616CC084987A1' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Exposes model-aware operations for AI agents using a stable tool contract.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-684CE8475E3742C3";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-684CE8475E3742C3' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Projects the canonical semantic model into SysML v2 without introducing a parallel authoring vocabulary.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-6A30985DAE158443";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-6A30985DAE158443' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Model Authoring maintains stable IDs that anchor requirement and ownership traces across generated artifacts.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-6AE5E47F9B603D4C";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-6AE5E47F9B603D4C' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Runs through englobster and report scripts in validation workflows.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-6C18BB27FE609A57";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-6C18BB27FE609A57' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Artifact Generation turns modeled intent into publication and exchange outputs used by engineers and tools.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-6C452A9ADB07E251";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-6C452A9ADB07E251' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Executed via engprocess, the Go API and the MCP process tools; engws release-check runs its flow version check.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-6F254BFA753130E5";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-6F254BFA753130E5' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Traceability and Compliance protects evidence integrity and detects drift in requirement-test links.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-7665B6A26DAA1CEE";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-7665B6A26DAA1CEE' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Projects behavior machines into Quint specifications and records bounded model-checking results as formal evidence.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-76BDF5060659372C";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-76BDF5060659372C' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Run via engtrace or as part of engdoc; fails the build on dangling code trace links.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-7AF1FF009F5145C9";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-7AF1FF009F5145C9' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Provides canonical model structures to validators, generators, and MCP handlers.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-7D5202776F5C7153";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-7D5202776F5C7153' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Maps modeled controls, risks, and implementations into OSCAL system security plan, assessment results, and plan of action and milestones structures.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-852616E4E66A267B";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-852616E4E66A267B' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Enforces workspace boundaries, exact semantic versions, one source kind per dependency, CUE module identity, and acyclic references.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-8960978BD71D6573";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-8960978BD71D6573' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Ensures views respect include/exclude boundaries and stable root scopes.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-897F2A86A4FD8145";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-897F2A86A4FD8145' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Shipped as reusable package APIs consumed by command entrypoints.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-8DDD01FA1551F393";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-8DDD01FA1551F393' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Artifact Generation coordinates projections, templates, and exporters while preserving stable output contracts.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-8F182F5747F720B7";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-8F182F5747F720B7' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Preserves control, threat, and risk semantics during model-to-Gemara transformation.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-8F667F63AC5D10AA";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-8F667F63AC5D10AA' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Model Authoring is deployed as CLI and package boundaries that can evolve without disrupting validation and export engines.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-8FCDFB755769AC64";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-8FCDFB755769AC64' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Maintains deterministic invocation paths for reproducible artifact updates.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-911646C7D11C0EDE";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-911646C7D11C0EDE' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Rolls up requirement status as implemented, verified, delegated, or orphan, and flags untraceable delegations.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-925975803E1D5A2B";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-925975803E1D5A2B' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Parses source as data without executing it, reads the base revision with git show and never a checkout, validates imported reports against a published schema and writes no timestamps or absolute paths.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-92C3E940828C507B";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-92C3E940828C507B' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Preserves control and risk semantics during model-to-OSCAL transformation.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-93AC01AD1CCA06D2";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-93AC01AD1CCA06D2' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Traceability and Compliance is the system-of-record path for requirement linkage quality.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-992426D05D9E73AA";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-992426D05D9E73AA' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Keys each invariant to its requirements and each counterexample step to a transition ID, and writes sha256-bound results that the trace matrix reads as analysis evidence.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-9AB2672A425E9570";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-9AB2672A425E9570' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Keeps tool results tied to stable architecture IDs for explainable agent actions.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-9B3412E1DF5D8415";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-9B3412E1DF5D8415' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Emits one deterministic Quint module per machine and invokes the pinned Quint CLI once per invariant in run mode or Apalache in verify mode.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-9CB6CCD1139E3E22";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-9CB6CCD1139E3E22' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Links each mutation behavior to requirements and preserves stable identifiers through the YAML AST merge.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-A0BF897B95B83EB9";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-A0BF897B95B83EB9' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Executed through engtrlc in CI and local assurance workflows.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-A88BA99695796FFD";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-A88BA99695796FFD' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Ensures requirement/entity links remain analyzable and deterministic.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-A8F39111723DA45F";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-A8F39111723DA45F' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Executes during generation and analysis workflows using repository-local sources.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-A955E57961E22CAB";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-A955E57961E22CAB' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Embedded as reusable generation pipeline functionality.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-A9F2DCF060A175B6";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-A9F2DCF060A175B6' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Reads the composition the system composition resolves and writes the projection JSON, the coverage JSON and one Gemara mapping document per standard.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-AA8A3CDB4934D025";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-AA8A3CDB4934D025' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Integrates TRLC outputs and inferred verification links for report generation.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-AD1112DA7D685F02";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-AD1112DA7D685F02' : EngineeringConcern {
        attribute 'narrative' : 'String' = "MCP Integration processes JSON-RPC requests and returns structured, schema-versioned tool payloads.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-AEF4D1D117DB863E";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-AEF4D1D117DB863E' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Carries security model sections in deterministic, reviewable output format.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-AF1DBB54A931ACA2";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-AF1DBB54A931ACA2' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Emits diagnostics consumed by CLIs, CI, and MCP preflight logic.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-B183907C1AD29438";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-B183907C1AD29438' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Invoked through engdoc for local and CI document generation.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-B25E6415F9F5FA07";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-B25E6415F9F5FA07' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Validation and Analysis preserves model correctness and derives implementation evidence from repository artifacts.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-B3FBAB33E39F3F84";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-B3FBAB33E39F3F84' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Renders the model into OpenSSF Gemara L1-L7 catalogs and logs validated by the Gemara SDK.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-B7AF1FD76E616688";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-B7AF1FD76E616688' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Turns sheets and symbols with EM_BLOCK, EM_IF, EM_REQ and EM_PART into trace items, so a requirement allocated to a block is implemented by the board and each hardware interface has one row with its hardware and its software.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-BA23612F92FBE512";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-BA23612F92FBE512' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Renders authoritative human-facing architecture documents from modeled content.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-BA3BE48B371B1491";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-BA3BE48B371B1491' : EngineeringConcern {
        attribute 'narrative' : 'String' = "MCP Integration reports tool-specific IDs to keep agent actions tied to model entities.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-BABE05ECF7C77362";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-BABE05ECF7C77362' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Validation and Analysis links requirements to code/runtime/test evidence for impact-oriented planning.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-BB3C73A52FE8E9B6";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-BB3C73A52FE8E9B6' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Projects architecture and deployment metadata into Structurizr DSL.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-BD5938ED1C1C7CD3";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-BD5938ED1C1C7CD3' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Gives a KiCad design the checks code has (ownership, links, trace, interfaces and types) by reading the schematic and its netlist against the electronics document and reporting each finding as a diagnostic with a code.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-C0A3497ECFCB4EA8";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-C0A3497ECFCB4EA8' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Binds each subsystem's provides/requires contract to the parent's allocations and satisfactions without modifying the subsystem.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-C1FB8834BB75ACA0";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-C1FB8834BB75ACA0' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Rejects unknown fields, invalid cross-field constraints, invalid parsing states, and unresolved core model references with path-aware diagnostics.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-C40A14C329790825";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-C40A14C329790825' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Rejects unknown fields, conflicting operations, stale source content, and invalid candidates before replacement.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-C76DDBEBD8D44F0C";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-C76DDBEBD8D44F0C' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Traceability and Compliance ensures requirement lineage and assurance artifacts remain verifiable.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-C7A5328168086773";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-C7A5328168086773' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Runs as core library checks in local and CI execution paths.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-CD2F9656A07F8403";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-CD2F9656A07F8403' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Model Authoring defines how authored architecture inputs remain stable and composable across the repository.\nIt establishes document contracts for catalog, architecture, requirements, and design files.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-D6F5D0DCC43177F8";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-D6F5D0DCC43177F8' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Artifact Generation carries stable IDs and evidence references into AI, docs, and exchange formats.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-D88BE2C7113B11AA";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-D88BE2C7113B11AA' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Exposes only what the selected publications of each dependency make visible and holds definitions only, no run of a flow and no measurement.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-D8D3E9CDBEC6C024";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-D8D3E9CDBEC6C024' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Carries control-to-threat mappings and verification evidence into the Gemara evaluation and audit logs.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-DA6AAD7EC39AF1DC";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-DA6AAD7EC39AF1DC' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Git repositories and OCI modules are materialized in the gitignored .engmod cache; an engmod.work.yml file can replace module paths with sibling repositories for offline multi-repository development.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-DA84307D39553E15";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-DA84307D39553E15' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Ensures exported topology reflects intended trust boundaries and relationships.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-DCC1FC3B91A5FFDF";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-DCC1FC3B91A5FFDF' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Scopes code to the nearest enclosing model root so a parent never claims a child model's links.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-DD1576187CB999D8";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-DD1576187CB999D8' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Executed via engoscal as part of assurance pipelines.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-E71E920E043549C4";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-E71E920E043549C4' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Produces package and requirement artifacts consumed by LOBSTER and checks.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-E72B950676ED1DF3";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-E72B950676ED1DF3' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Blocks malformed or unsafe model transitions before downstream processing.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-E7488CE9E15D1599";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-E7488CE9E15D1599' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Reads the manifest health block, the model and the code map, reports through enghealth and the validation diagnostics, and exchanges reports in the neutral engmod-health/1 format and as SARIF 2.1.0.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-E7984E5DDD499C01";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-E7984E5DDD499C01' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Validates schema-versioned canonical YAML inputs, resolves explicit companion-document references with legacy defaults, and assembles one normalized bundle.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-E83FAB2A9660507F";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-E83FAB2A9660507F' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Runs through the engchange CLI or reusable Go API in local developer workflows.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-E92C203A57544F35";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-E92C203A57544F35' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Supplies inferred ownership and trace candidates to documentation, MCP, and reporting flows.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-EA82BCF173D8B259";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-EA82BCF173D8B259' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Maps flows, boundaries, threats, and controls into external schema structures.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-EC1862D562E3A26A";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-EC1862D562E3A26A' : EngineeringConcern {
        attribute 'narrative' : 'String' = "MCP Integration runs as stdio server endpoints invoked by agent runtimes.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-EE18DCA67540A415";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-EE18DCA67540A415' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Publishes vector, principle, guidance, control, capability, threat, risk, evaluation, enforcement, and audit documents, with an optional OSCAL catalog and assessment-results bridge.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-F5995E41D1C4E3B0";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-F5995E41D1C4E3B0' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Converts requirement and test link evidence into LOBSTER activity traces.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-F658BD7AF5B1F68A";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-F658BD7AF5B1F68A' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Runs locally and in CI as a Go library and the engkicad CLI. The checks never run KiCad, which a project runs to export the netlist, the ERC and DRC reports and the BOMs; only engkicad release runs kicad-cli (or a wrapper that starts it in a container), with no shell, in the model folder.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-F7295D5F1BEB3081";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-F7295D5F1BEB3081' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Maintains stable threat and control IDs through export outputs.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-FB84C601F1F7B7F9";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-FB84C601F1F7B7F9' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Runs through engsysml locally and in CI with deterministic textual and project interchange outputs.";
    }

    @EngineeringElement {
        sourceId = "CONCERN-FE65550D2E893910";
        conceptKind = "concern_usage";
    }
    concern 'CONCERN-FE65550D2E893910' : EngineeringConcern {
        attribute 'narrative' : 'String' = "Traceability and Compliance integrates requirement, test, and report surfaces through shared ID contracts.";
    }

    @EngineeringElement {
        sourceId = "COND-BEHAVIOR-STATE-FREE-FLOATING";
        conceptKind = "engineering_extension";
    }
    attribute 'COND-BEHAVIOR-STATE-FREE-FLOATING';

    @EngineeringElement {
        sourceId = "COND-CATALOG-REFERENCES-RESOLVE";
        conceptKind = "engineering_extension";
    }
    attribute 'COND-CATALOG-REFERENCES-RESOLVE';

    @EngineeringElement {
        sourceId = "COND-CODE-TRACE-LINK-DANGLING";
        conceptKind = "engineering_extension";
    }
    attribute 'COND-CODE-TRACE-LINK-DANGLING';

    @EngineeringElement {
        sourceId = "COND-CUE-REGISTRY-NONE";
        conceptKind = "engineering_extension";
    }
    attribute 'COND-CUE-REGISTRY-NONE';

    @EngineeringElement {
        sourceId = "COND-EXTERNAL-SCHEMA-AVAILABLE";
        conceptKind = "engineering_extension";
    }
    attribute 'COND-EXTERNAL-SCHEMA-AVAILABLE';

    @EngineeringElement {
        sourceId = "COND-LIFECYCLE-BLOCK-INCOMPLETE";
        conceptKind = "engineering_extension";
    }
    attribute 'COND-LIFECYCLE-BLOCK-INCOMPLETE';

    @EngineeringElement {
        sourceId = "COND-PATH-ARGUMENT-OUTSIDE-WORKSPACE";
        conceptKind = "engineering_extension";
    }
    attribute 'COND-PATH-ARGUMENT-OUTSIDE-WORKSPACE';

    @EngineeringElement {
        sourceId = "COND-REFERENCED-URI-LOCAL";
        conceptKind = "engineering_extension";
    }
    attribute 'COND-REFERENCED-URI-LOCAL';

    @EngineeringElement {
        sourceId = "COND-REMOVED-FIELD-AUTHORED";
        conceptKind = "engineering_extension";
    }
    attribute 'COND-REMOVED-FIELD-AUTHORED';

    @EngineeringElement {
        sourceId = "COND-REQUIRED-SWITCH-WRONG";
        conceptKind = "engineering_extension";
    }
    attribute 'COND-REQUIRED-SWITCH-WRONG';

    @EngineeringElement {
        sourceId = "COND-REQUIREMENT-TRACE-COMPLETE";
        conceptKind = "engineering_extension";
    }
    attribute 'COND-REQUIREMENT-TRACE-COMPLETE';

    @EngineeringElement {
        sourceId = "COND-REQUIREMENTS-APPLY-UNSAFE";
        conceptKind = "engineering_extension";
    }
    attribute 'COND-REQUIREMENTS-APPLY-UNSAFE';

    @EngineeringElement {
        sourceId = "COND-SCHEMA-CHECKS-MISMATCH";
        conceptKind = "engineering_extension";
    }
    attribute 'COND-SCHEMA-CHECKS-MISMATCH';

    @EngineeringElement {
        sourceId = "COND-SPLIT-DOCUMENT-CONFLICT";
        conceptKind = "engineering_extension";
    }
    attribute 'COND-SPLIT-DOCUMENT-CONFLICT';

    @EngineeringElement {
        sourceId = "COND-SUBSYSTEM-REF-CYCLE";
        conceptKind = "engineering_extension";
    }
    attribute 'COND-SUBSYSTEM-REF-CYCLE';

    @EngineeringElement {
        sourceId = "COND-SUBSYSTEM-REF-OUTSIDE-WORKSPACE";
        conceptKind = "engineering_extension";
    }
    attribute 'COND-SUBSYSTEM-REF-OUTSIDE-WORKSPACE';

    @EngineeringElement {
        sourceId = "COND-SYSML-COVERAGE-INCOMPLETE";
        conceptKind = "engineering_extension";
    }
    attribute 'COND-SYSML-COVERAGE-INCOMPLETE';

    @EngineeringElement {
        sourceId = "COND-TIER-ONLY-ERRORS";
        conceptKind = "engineering_extension";
    }
    attribute 'COND-TIER-ONLY-ERRORS';

    @EngineeringElement {
        sourceId = "CTRL-ACCEPTANCE-RECORD-CHECK";
        conceptKind = "engineering_extension";
    }
    attribute 'CTRL-ACCEPTANCE-RECORD-CHECK';

    @EngineeringElement {
        sourceId = "CTRL-ARTIFACT-FRESHNESS-GATE";
        conceptKind = "engineering_extension";
    }
    attribute 'CTRL-ARTIFACT-FRESHNESS-GATE';

    @EngineeringElement {
        sourceId = "CTRL-ARTIFACT-SCAN-BOUNDS";
        conceptKind = "engineering_extension";
    }
    attribute 'CTRL-ARTIFACT-SCAN-BOUNDS';

    @EngineeringElement {
        sourceId = "CTRL-CHILD-USER-NONDISCLOSURE";
        conceptKind = "engineering_extension";
    }
    attribute 'CTRL-CHILD-USER-NONDISCLOSURE';

    @EngineeringElement {
        sourceId = "CTRL-FINGERPRINT-COVERAGE";
        conceptKind = "engineering_extension";
    }
    attribute 'CTRL-FINGERPRINT-COVERAGE';

    @EngineeringElement {
        sourceId = "CTRL-GIT-REF-VALIDATION";
        conceptKind = "engineering_extension";
    }
    attribute 'CTRL-GIT-REF-VALIDATION';

    @EngineeringElement {
        sourceId = "CTRL-GO-WORK-INPUT-VALIDATION";
        conceptKind = "engineering_extension";
    }
    attribute 'CTRL-GO-WORK-INPUT-VALIDATION';

    @EngineeringElement {
        sourceId = "CTRL-LINK-REVIEW-RECORD";
        conceptKind = "engineering_extension";
    }
    attribute 'CTRL-LINK-REVIEW-RECORD';

    @EngineeringElement {
        sourceId = "CTRL-MCP-PATH-BOUNDARY";
        conceptKind = "engineering_extension";
    }
    attribute 'CTRL-MCP-PATH-BOUNDARY';

    @EngineeringElement {
        sourceId = "CTRL-NO-PUBLIC-REGISTRY-DEFAULT";
        conceptKind = "engineering_extension";
    }
    attribute 'CTRL-NO-PUBLIC-REGISTRY-DEFAULT';

    @EngineeringElement {
        sourceId = "CTRL-REPO-LOCAL-WRITES";
        conceptKind = "engineering_extension";
    }
    attribute 'CTRL-REPO-LOCAL-WRITES';

    @EngineeringElement {
        sourceId = "CTRL-STRICT-MCP-INPUT-SCHEMA";
        conceptKind = "engineering_extension";
    }
    attribute 'CTRL-STRICT-MCP-INPUT-SCHEMA';

    @EngineeringElement {
        sourceId = "CTRL-TRACE-LINK-INTEGRITY";
        conceptKind = "engineering_extension";
    }
    attribute 'CTRL-TRACE-LINK-INTEGRITY';

    @EngineeringElement {
        sourceId = "CTRL-TRACEABILITY-COVERAGE";
        conceptKind = "engineering_extension";
    }
    attribute 'CTRL-TRACEABILITY-COVERAGE';

    @EngineeringElement {
        sourceId = "DATA-AIRBORNE-READINESS-PACKAGE";
        conceptKind = "engineering_extension";
    }
    attribute 'DATA-AIRBORNE-READINESS-PACKAGE';

    @EngineeringElement {
        sourceId = "DATA-ARCHITECTURE-DECISION-RECORDS";
        conceptKind = "engineering_extension";
    }
    attribute 'DATA-ARCHITECTURE-DECISION-RECORDS';

    @EngineeringElement {
        sourceId = "DATA-ARCHITECTURE-DOCUMENT";
        conceptKind = "engineering_extension";
    }
    attribute 'DATA-ARCHITECTURE-DOCUMENT';

    @EngineeringElement {
        sourceId = "DATA-ARCHITECTURE-MODEL";
        conceptKind = "engineering_extension";
    }
    attribute 'DATA-ARCHITECTURE-MODEL';

    @EngineeringElement {
        sourceId = "DATA-CANONICAL-SEMANTIC-MODEL";
        conceptKind = "engineering_extension";
    }
    attribute 'DATA-CANONICAL-SEMANTIC-MODEL';

    @EngineeringElement {
        sourceId = "DATA-CATALOG-USAGE";
        conceptKind = "engineering_extension";
    }
    attribute 'DATA-CATALOG-USAGE';

    @EngineeringElement {
        sourceId = "DATA-CODE-DECLARATIONS";
        conceptKind = "engineering_extension";
    }
    attribute 'DATA-CODE-DECLARATIONS';

    @EngineeringElement {
        sourceId = "DATA-COMPOSITION-RESULT";
        conceptKind = "engineering_extension";
    }
    attribute 'DATA-COMPOSITION-RESULT';

    @EngineeringElement {
        sourceId = "DATA-CONTRACT-ITEMS";
        conceptKind = "engineering_extension";
    }
    attribute 'DATA-CONTRACT-ITEMS';

    @EngineeringElement {
        sourceId = "DATA-DECISIONS-DOCUMENT";
        conceptKind = "engineering_extension";
    }
    attribute 'DATA-DECISIONS-DOCUMENT';

    @EngineeringElement {
        sourceId = "DATA-ENTITY-INDEX";
        conceptKind = "engineering_extension";
    }
    attribute 'DATA-ENTITY-INDEX';

    @EngineeringElement {
        sourceId = "DATA-GEMARA-DOCUMENTS";
        conceptKind = "engineering_extension";
    }
    attribute 'DATA-GEMARA-DOCUMENTS';

    @EngineeringElement {
        sourceId = "DATA-HEALTH-REPORT";
        conceptKind = "engineering_extension";
    }
    attribute 'DATA-HEALTH-REPORT';

    @EngineeringElement {
        sourceId = "DATA-KANI-RUN-RECORD";
        conceptKind = "engineering_extension";
    }
    attribute 'DATA-KANI-RUN-RECORD';

    @EngineeringElement {
        sourceId = "DATA-KICAD-DESIGN";
        conceptKind = "engineering_extension";
    }
    attribute 'DATA-KICAD-DESIGN';

    @EngineeringElement {
        sourceId = "DATA-LINK-USE";
        conceptKind = "engineering_extension";
    }
    attribute 'DATA-LINK-USE';

    @EngineeringElement {
        sourceId = "DATA-LOBSTER-ACTIVITY";
        conceptKind = "engineering_extension";
    }
    attribute 'DATA-LOBSTER-ACTIVITY';

    @EngineeringElement {
        sourceId = "DATA-LOBSTER-TRACE-REPORT";
        conceptKind = "engineering_extension";
    }
    attribute 'DATA-LOBSTER-TRACE-REPORT';

    @EngineeringElement {
        sourceId = "DATA-MCP-TOOL-RESULT";
        conceptKind = "engineering_extension";
    }
    attribute 'DATA-MCP-TOOL-RESULT';

    @EngineeringElement {
        sourceId = "DATA-MODEL-AUTHORING-CONTRACT";
        conceptKind = "engineering_extension";
    }
    attribute 'DATA-MODEL-AUTHORING-CONTRACT';

    @EngineeringElement {
        sourceId = "DATA-MODEL-BUNDLE";
        conceptKind = "engineering_extension";
    }
    attribute 'DATA-MODEL-BUNDLE';

    @EngineeringElement {
        sourceId = "DATA-MODEL-DIAGNOSTICS";
        conceptKind = "engineering_extension";
    }
    attribute 'DATA-MODEL-DIAGNOSTICS';

    @EngineeringElement {
        sourceId = "DATA-MODEL-DIFF";
        conceptKind = "engineering_extension";
    }
    attribute 'DATA-MODEL-DIFF';

    @EngineeringElement {
        sourceId = "DATA-MODEL-MODULE-ARCHIVE";
        conceptKind = "engineering_extension";
    }
    attribute 'DATA-MODEL-MODULE-ARCHIVE';

    @EngineeringElement {
        sourceId = "DATA-NAF-V4-ARCHITECTURE";
        conceptKind = "engineering_extension";
    }
    attribute 'DATA-NAF-V4-ARCHITECTURE';

    @EngineeringElement {
        sourceId = "DATA-OPEN-OTM-JSON";
        conceptKind = "engineering_extension";
    }
    attribute 'DATA-OPEN-OTM-JSON';

    @EngineeringElement {
        sourceId = "DATA-OSCAL-DOCUMENTS";
        conceptKind = "engineering_extension";
    }
    attribute 'DATA-OSCAL-DOCUMENTS';

    @EngineeringElement {
        sourceId = "DATA-PROCESS-PROJECTION";
        conceptKind = "engineering_extension";
    }
    attribute 'DATA-PROCESS-PROJECTION';

    @EngineeringElement {
        sourceId = "DATA-QUINT-SPECIFICATION";
        conceptKind = "engineering_extension";
    }
    attribute 'DATA-QUINT-SPECIFICATION';

    @EngineeringElement {
        sourceId = "DATA-REQUIREMENT-LINK-STATUS";
        conceptKind = "engineering_extension";
    }
    attribute 'DATA-REQUIREMENT-LINK-STATUS';

    @EngineeringElement {
        sourceId = "DATA-REQUIREMENTS-DELTA";
        conceptKind = "engineering_extension";
    }
    attribute 'DATA-REQUIREMENTS-DELTA';

    @EngineeringElement {
        sourceId = "DATA-REQUIREMENTS-DIFF";
        conceptKind = "engineering_extension";
    }
    attribute 'DATA-REQUIREMENTS-DIFF';

    @EngineeringElement {
        sourceId = "DATA-REQUIREMENTS-DOCUMENT";
        conceptKind = "engineering_extension";
    }
    attribute 'DATA-REQUIREMENTS-DOCUMENT';

    @EngineeringElement {
        sourceId = "DATA-STRUCTURIZR-DSL";
        conceptKind = "engineering_extension";
    }
    attribute 'DATA-STRUCTURIZR-DSL';

    @EngineeringElement {
        sourceId = "DATA-SYSML-V2-METAMODEL";
        conceptKind = "engineering_extension";
    }
    attribute 'DATA-SYSML-V2-METAMODEL';

    @EngineeringElement {
        sourceId = "DATA-SYSML-V2-MODEL";
        conceptKind = "engineering_extension";
    }
    attribute 'DATA-SYSML-V2-MODEL';

    @EngineeringElement {
        sourceId = "DATA-THREAT-DRAGON-JSON";
        conceptKind = "engineering_extension";
    }
    attribute 'DATA-THREAT-DRAGON-JSON';

    @EngineeringElement {
        sourceId = "DATA-TRACE-MATRIX";
        conceptKind = "engineering_extension";
    }
    attribute 'DATA-TRACE-MATRIX';

    @EngineeringElement {
        sourceId = "DATA-TRLC-PACKAGE";
        conceptKind = "engineering_extension";
    }
    attribute 'DATA-TRLC-PACKAGE';

    @EngineeringElement {
        sourceId = "DATA-TRLC-REQUIREMENTS";
        conceptKind = "engineering_extension";
    }
    attribute 'DATA-TRLC-REQUIREMENTS';

    @EngineeringElement {
        sourceId = "DATA-VIEW-DIAGRAM";
        conceptKind = "engineering_extension";
    }
    attribute 'DATA-VIEW-DIAGRAM';

    @EngineeringElement {
        sourceId = "DATA-VIEW-PROJECTION";
        conceptKind = "engineering_extension";
    }
    attribute 'DATA-VIEW-PROJECTION';

    @EngineeringElement {
        sourceId = "DEC-CODE-EXEMPT-MODEL-ONLY";
        conceptKind = "engineering_extension";
    }
    attribute 'DEC-CODE-EXEMPT-MODEL-ONLY';

    @EngineeringElement {
        sourceId = "DEC-HEALTH-AI-DECIDES-2026-12-11";
        conceptKind = "engineering_extension";
    }
    attribute 'DEC-HEALTH-AI-DECIDES-2026-12-11';

    @EngineeringElement {
        sourceId = "DEC-HEALTH-BASELINE";
        conceptKind = "engineering_extension";
    }
    attribute 'DEC-HEALTH-BASELINE';

    @EngineeringElement {
        sourceId = "DEC-HEALTH-BOARD-SIMULATORS-2026-12-11";
        conceptKind = "engineering_extension";
    }
    attribute 'DEC-HEALTH-BOARD-SIMULATORS-2026-12-11';

    @EngineeringElement {
        sourceId = "DEC-HEALTH-EA-2026-12-09";
        conceptKind = "engineering_extension";
    }
    attribute 'DEC-HEALTH-EA-2026-12-09';

    @EngineeringElement {
        sourceId = "DEC-HEALTH-EA-BOARD-SIMULATORS-2026-12-14";
        conceptKind = "engineering_extension";
    }
    attribute 'DEC-HEALTH-EA-BOARD-SIMULATORS-2026-12-14';

    @EngineeringElement {
        sourceId = "DEC-HEALTH-EA-FIELDS-2026-12-10";
        conceptKind = "engineering_extension";
    }
    attribute 'DEC-HEALTH-EA-FIELDS-2026-12-10';

    @EngineeringElement {
        sourceId = "DEC-HEALTH-ELECTRONICS-2026-12-11";
        conceptKind = "engineering_extension";
    }
    attribute 'DEC-HEALTH-ELECTRONICS-2026-12-11';

    @EngineeringElement {
        sourceId = "DEC-HEALTH-ELECTRONICS-DESIGN-2026-12-11";
        conceptKind = "engineering_extension";
    }
    attribute 'DEC-HEALTH-ELECTRONICS-DESIGN-2026-12-11';

    @EngineeringElement {
        sourceId = "DEC-HEALTH-HUMAN-REVIEW-2026-11-27";
        conceptKind = "engineering_extension";
    }
    attribute 'DEC-HEALTH-HUMAN-REVIEW-2026-11-27';

    @EngineeringElement {
        sourceId = "DEC-HEALTH-HUMAN-REVIEW-2026-12-01";
        conceptKind = "engineering_extension";
    }
    attribute 'DEC-HEALTH-HUMAN-REVIEW-2026-12-01';

    @EngineeringElement {
        sourceId = "DEC-HEALTH-HUMAN-REVIEW-2026-12-03";
        conceptKind = "engineering_extension";
    }
    attribute 'DEC-HEALTH-HUMAN-REVIEW-2026-12-03';

    @EngineeringElement {
        sourceId = "DEC-HEALTH-HUMAN-REVIEW-2026-12-07";
        conceptKind = "engineering_extension";
    }
    attribute 'DEC-HEALTH-HUMAN-REVIEW-2026-12-07';

    @EngineeringElement {
        sourceId = "DEC-HEALTH-HUMAN-REVIEW-2026-12-08";
        conceptKind = "engineering_extension";
    }
    attribute 'DEC-HEALTH-HUMAN-REVIEW-2026-12-08';

    @EngineeringElement {
        sourceId = "DEC-HEALTH-REGISTRY-2026-12-15";
        conceptKind = "engineering_extension";
    }
    attribute 'DEC-HEALTH-REGISTRY-2026-12-15';

    @EngineeringElement {
        sourceId = "DEC-HEALTH-STRATEGY-2026-12-08";
        conceptKind = "engineering_extension";
    }
    attribute 'DEC-HEALTH-STRATEGY-2026-12-08';

    @EngineeringElement {
        sourceId = "DEC-HEALTH-STRATEGY-API-2026-12-09";
        conceptKind = "engineering_extension";
    }
    attribute 'DEC-HEALTH-STRATEGY-API-2026-12-09';

    @EngineeringElement {
        sourceId = "DEC-REQUIREMENT-REVIEW-2026-12-03";
        conceptKind = "engineering_extension";
    }
    attribute 'DEC-REQUIREMENT-REVIEW-2026-12-03';

    @EngineeringElement {
        sourceId = "DEC-TIER-OPERATIONAL";
        conceptKind = "engineering_extension";
    }
    attribute 'DEC-TIER-OPERATIONAL';

    @EngineeringElement {
        sourceId = "DEP-CI-PIPELINE";
        conceptKind = "part_definition";
    }
    part def 'DEP-CI-PIPELINE' {
        attribute 'environment' : 'String' = "ci";
        attribute 'region' : 'String' = "hosted";
        attribute 'namespace' : 'String' = "engineering-model-go";
        attribute 'trustZone' : 'String' = "automation";
    }

    @EngineeringElement {
        sourceId = "DEP-LOCAL-WORKSPACE";
        conceptKind = "part_definition";
    }
    part def 'DEP-LOCAL-WORKSPACE' {
        attribute 'environment' : 'String' = "dev";
        attribute 'region' : 'String' = "local";
        attribute 'namespace' : 'String' = "engineering-model-go";
        attribute 'trustZone' : 'String' = "developer";
    }

    @EngineeringElement {
        sourceId = "DO-AIRBORNE-READINESS-PACKAGE";
        conceptKind = "item_definition";
    }
    item def 'DO-AIRBORNE-READINESS-PACKAGE' {
        attribute 'schemaRef' : 'String' = "internal/export/airborne/airborne_assurance.go";
        attribute 'classification' : 'String' = "exchange-artifact";
    }

    @EngineeringElement {
        sourceId = "DO-ARCHITECTURE-DOCUMENT";
        conceptKind = "item_definition";
    }
    item def 'DO-ARCHITECTURE-DOCUMENT' {
        attribute 'schemaRef' : 'String' = "generated/ARCHITECTURE.adoc";
        attribute 'classification' : 'String' = "exchange-artifact";
    }

    @EngineeringElement {
        sourceId = "DO-ARCHITECTURE-MODEL";
        conceptKind = "item_definition";
    }
    item def 'DO-ARCHITECTURE-MODEL' {
        attribute 'schemaRef' : 'String' = "internal/model/schema/architecture.cue";
        attribute 'classification' : 'String' = "design-source";
    }

    @EngineeringElement {
        sourceId = "DO-CANONICAL-SEMANTIC-MODEL";
        conceptKind = "item_definition";
    }
    item def 'DO-CANONICAL-SEMANTIC-MODEL' {
        attribute 'schemaRef' : 'String' = "internal/model/semantic.go";
        attribute 'classification' : 'String' = "design-source";
    }

    @EngineeringElement {
        sourceId = "DO-CATALOG-USAGE";
        conceptKind = "item_definition";
    }
    item def 'DO-CATALOG-USAGE' {
        attribute 'schemaRef' : 'String' = "internal/reqlint/catalog_usage.go";
        attribute 'classification' : 'String' = "design-index";
    }

    @EngineeringElement {
        sourceId = "DO-CODE-DECLARATIONS";
        conceptKind = "item_definition";
    }
    item def 'DO-CODE-DECLARATIONS' {
        attribute 'schemaRef' : 'String' = "internal/codemap/declarations.go";
        attribute 'classification' : 'String' = "code-index";
    }

    @EngineeringElement {
        sourceId = "DO-COMPOSITION-RESULT";
        conceptKind = "item_definition";
    }
    item def 'DO-COMPOSITION-RESULT' {
        attribute 'schemaRef' : 'String' = "internal/composition/composition.go";
        attribute 'classification' : 'String' = "design-source";
    }

    @EngineeringElement {
        sourceId = "DO-CONTRACT-ITEMS";
        conceptKind = "item_definition";
    }
    item def 'DO-CONTRACT-ITEMS' {
        attribute 'schemaRef' : 'String' = "internal/reqlinks/reqlinks.go";
        attribute 'classification' : 'String' = "published-contract";
    }

    @EngineeringElement {
        sourceId = "DO-ENTITY-INDEX";
        conceptKind = "item_definition";
    }
    item def 'DO-ENTITY-INDEX' {
        attribute 'schemaRef' : 'String' = "internal/model/entities.go";
        attribute 'classification' : 'String' = "design-index";
    }

    @EngineeringElement {
        sourceId = "DO-GEMARA-DOCUMENTS";
        conceptKind = "item_definition";
    }
    item def 'DO-GEMARA-DOCUMENTS' {
        attribute 'schemaRef' : 'String' = "internal/export/gemara/gemara_export.go";
        attribute 'classification' : 'String' = "exchange-artifact";
    }

    @EngineeringElement {
        sourceId = "DO-HEALTH-REPORT";
        conceptKind = "item_definition";
    }
    item def 'DO-HEALTH-REPORT' {
        attribute 'schemaRef' : 'String' = "docs/health-report.schema.json";
        attribute 'classification' : 'String' = "exchange-artifact";
    }

    @EngineeringElement {
        sourceId = "DO-KANI-RUN-RECORD";
        conceptKind = "item_definition";
    }
    item def 'DO-KANI-RUN-RECORD' {
        attribute 'schemaRef' : 'String' = "internal/kani/results.go";
        attribute 'classification' : 'String' = "exchange-artifact";
    }

    @EngineeringElement {
        sourceId = "DO-KICAD-DESIGN";
        conceptKind = "item_definition";
    }
    item def 'DO-KICAD-DESIGN' {
        attribute 'schemaRef' : 'String' = "internal/kicad/schematic.go";
        attribute 'classification' : 'String' = "design-source";
    }

    @EngineeringElement {
        sourceId = "DO-LINK-USE";
        conceptKind = "item_definition";
    }
    item def 'DO-LINK-USE' {
        attribute 'schemaRef' : 'String' = "internal/composition/workspace_users.go";
        attribute 'classification' : 'String' = "traceability-evidence";
    }

    @EngineeringElement {
        sourceId = "DO-LOBSTER-ACTIVITY";
        conceptKind = "item_definition";
    }
    item def 'DO-LOBSTER-ACTIVITY' {
        attribute 'schemaRef' : 'String' = "internal/export/lobster/lobster_export.go";
        attribute 'classification' : 'String' = "exchange-artifact";
    }

    @EngineeringElement {
        sourceId = "DO-MCP-TOOL-RESULT";
        conceptKind = "item_definition";
    }
    item def 'DO-MCP-TOOL-RESULT' {
        attribute 'schemaRef' : 'String' = "mcp.tool-response.v1";
        attribute 'classification' : 'String' = "runtime-api";
    }

    @EngineeringElement {
        sourceId = "DO-MODEL-AUTHORING-CONTRACT";
        conceptKind = "item_definition";
    }
    item def 'DO-MODEL-AUTHORING-CONTRACT' {
        attribute 'schemaRef' : 'String' = "internal/model/authoring.go";
        attribute 'classification' : 'String' = "design-source";
    }

    @EngineeringElement {
        sourceId = "DO-MODEL-BUNDLE";
        conceptKind = "item_definition";
    }
    item def 'DO-MODEL-BUNDLE' {
        attribute 'schemaRef' : 'String' = "internal/model/types.go";
        attribute 'classification' : 'String' = "design-source";
    }

    @EngineeringElement {
        sourceId = "DO-MODEL-DIAGNOSTICS";
        conceptKind = "item_definition";
    }
    item def 'DO-MODEL-DIAGNOSTICS' {
        attribute 'schemaRef' : 'String' = "internal/validate/diagnostic.go";
        attribute 'classification' : 'String' = "validation-result";
    }

    @EngineeringElement {
        sourceId = "DO-MODEL-DIFF";
        conceptKind = "item_definition";
    }
    item def 'DO-MODEL-DIFF' {
        attribute 'schemaRef' : 'String' = "api_diff.go";
        attribute 'classification' : 'String' = "model-change-preview";
    }

    @EngineeringElement {
        sourceId = "DO-MODEL-MODULE-ARCHIVE";
        conceptKind = "item_definition";
    }
    item def 'DO-MODEL-MODULE-ARCHIVE' {
        attribute 'schemaRef' : 'String' = "internal/composition/composition.go";
        attribute 'classification' : 'String' = "dependency-source";
    }

    @EngineeringElement {
        sourceId = "DO-NAF-V4-ARCHITECTURE";
        conceptKind = "item_definition";
    }
    item def 'DO-NAF-V4-ARCHITECTURE' {
        attribute 'schemaRef' : 'String' = "generated/ARCHITECTURE.naf.adoc";
        attribute 'classification' : 'String' = "architecture-product";
    }

    @EngineeringElement {
        sourceId = "DO-OPEN-OTM-JSON";
        conceptKind = "item_definition";
    }
    item def 'DO-OPEN-OTM-JSON' {
        attribute 'schemaRef' : 'String' = "internal/export/threatmodel/threat_model_export.go";
        attribute 'classification' : 'String' = "exchange-artifact";
    }

    @EngineeringElement {
        sourceId = "DO-OSCAL-DOCUMENTS";
        conceptKind = "item_definition";
    }
    item def 'DO-OSCAL-DOCUMENTS' {
        attribute 'schemaRef' : 'String' = "internal/export/oscal/oscal_ssp.go";
        attribute 'classification' : 'String' = "exchange-artifact";
    }

    @EngineeringElement {
        sourceId = "DO-PROCESS-PROJECTION";
        conceptKind = "item_definition";
    }
    item def 'DO-PROCESS-PROJECTION' {
        attribute 'schemaRef' : 'String' = "internal/process/projection.go";
        attribute 'classification' : 'String' = "exchange-artifact";
    }

    @EngineeringElement {
        sourceId = "DO-QUINT-SPECIFICATION";
        conceptKind = "item_definition";
    }
    item def 'DO-QUINT-SPECIFICATION' {
        attribute 'schemaRef' : 'String' = "internal/export/quint/quint_export.go";
        attribute 'classification' : 'String' = "exchange-artifact";
    }

    @EngineeringElement {
        sourceId = "DO-REQUIREMENT-LINK-STATUS";
        conceptKind = "item_definition";
    }
    item def 'DO-REQUIREMENT-LINK-STATUS' {
        attribute 'schemaRef' : 'String' = "internal/reqlinks/evaluate.go";
        attribute 'classification' : 'String' = "traceability-evidence";
    }

    @EngineeringElement {
        sourceId = "DO-REQUIREMENTS-DELTA";
        conceptKind = "item_definition";
    }
    item def 'DO-REQUIREMENTS-DELTA' {
        attribute 'schemaRef' : 'String' = "internal/reqdelta/requirements_delta.go";
        attribute 'classification' : 'String' = "model-change";
    }

    @EngineeringElement {
        sourceId = "DO-REQUIREMENTS-DIFF";
        conceptKind = "item_definition";
    }
    item def 'DO-REQUIREMENTS-DIFF' {
        attribute 'schemaRef' : 'String' = "internal/reqdelta/requirements_delta.go";
        attribute 'classification' : 'String' = "model-change-preview";
    }

    @EngineeringElement {
        sourceId = "DO-REQUIREMENTS-DOCUMENT";
        conceptKind = "item_definition";
    }
    item def 'DO-REQUIREMENTS-DOCUMENT' {
        attribute 'schemaRef' : 'String' = "internal/model/schema/requirements.cue";
        attribute 'classification' : 'String' = "requirements-source";
    }

    @EngineeringElement {
        sourceId = "DO-STRUCTURIZR-DSL";
        conceptKind = "item_definition";
    }
    item def 'DO-STRUCTURIZR-DSL' {
        attribute 'schemaRef' : 'String' = "generated/STRUCTURIZR.dsl";
        attribute 'classification' : 'String' = "exchange-artifact";
    }

    @EngineeringElement {
        sourceId = "DO-SYSML-V2-METAMODEL";
        conceptKind = "item_definition";
    }
    item def 'DO-SYSML-V2-METAMODEL' {
        attribute 'schemaRef' : 'String' = "internal/export/sysml/metamodel";
        attribute 'classification' : 'String' = "external-standard";
    }

    @EngineeringElement {
        sourceId = "DO-SYSML-V2-MODEL";
        conceptKind = "item_definition";
    }
    item def 'DO-SYSML-V2-MODEL' {
        attribute 'schemaRef' : 'String' = "generated/ARCHITECTURE.sysml";
        attribute 'classification' : 'String' = "exchange-artifact";
    }

    @EngineeringElement {
        sourceId = "DO-THREAT-DRAGON-JSON";
        conceptKind = "item_definition";
    }
    item def 'DO-THREAT-DRAGON-JSON' {
        attribute 'schemaRef' : 'String' = "generated/threat-dragon-v2.json";
        attribute 'classification' : 'String' = "exchange-artifact";
    }

    @EngineeringElement {
        sourceId = "DO-TRACE-MATRIX";
        conceptKind = "item_definition";
    }
    item def 'DO-TRACE-MATRIX' {
        attribute 'schemaRef' : 'String' = "internal/trace/trace_matrix.go";
        attribute 'classification' : 'String' = "traceability-evidence";
    }

    @EngineeringElement {
        sourceId = "DO-TRLC-REQUIREMENTS";
        conceptKind = "item_definition";
    }
    item def 'DO-TRLC-REQUIREMENTS' {
        attribute 'schemaRef' : 'String' = "generated/requirements/requirements.trlc";
        attribute 'classification' : 'String' = "exchange-artifact";
    }

    @EngineeringElement {
        sourceId = "DO-VIEW-DIAGRAM";
        conceptKind = "item_definition";
    }
    item def 'DO-VIEW-DIAGRAM' {
        attribute 'schemaRef' : 'String' = "generated/VIEW-ARCHITECTURE-INTENT.mmd";
        attribute 'classification' : 'String' = "exchange-artifact";
    }

    @EngineeringElement {
        sourceId = "DO-VIEW-PROJECTION";
        conceptKind = "item_definition";
    }
    item def 'DO-VIEW-PROJECTION' {
        attribute 'schemaRef' : 'String' = "internal/view/project.go";
        attribute 'classification' : 'String' = "derived-model";
    }

    @EngineeringElement {
        sourceId = "EVIDENCE-03F58A029D781E42";
        conceptKind = "engineering_extension";
    }
    attribute 'EVIDENCE-03F58A029D781E42';

    @EngineeringElement {
        sourceId = "EVIDENCE-04B8DB0AAB07CECF";
        conceptKind = "engineering_extension";
    }
    attribute 'EVIDENCE-04B8DB0AAB07CECF';

    @EngineeringElement {
        sourceId = "EVIDENCE-06698BF5EDB8C5FC";
        conceptKind = "engineering_extension";
    }
    attribute 'EVIDENCE-06698BF5EDB8C5FC';

    @EngineeringElement {
        sourceId = "EVIDENCE-07E41820BDD49C71";
        conceptKind = "engineering_extension";
    }
    attribute 'EVIDENCE-07E41820BDD49C71';

    @EngineeringElement {
        sourceId = "EVIDENCE-0C716E785B353071";
        conceptKind = "engineering_extension";
    }
    attribute 'EVIDENCE-0C716E785B353071';

    @EngineeringElement {
        sourceId = "EVIDENCE-139EC30ED19D5D0E";
        conceptKind = "engineering_extension";
    }
    attribute 'EVIDENCE-139EC30ED19D5D0E';

    @EngineeringElement {
        sourceId = "EVIDENCE-17D343CA44AF427E";
        conceptKind = "engineering_extension";
    }
    attribute 'EVIDENCE-17D343CA44AF427E';

    @EngineeringElement {
        sourceId = "EVIDENCE-1917E738757A785A";
        conceptKind = "engineering_extension";
    }
    attribute 'EVIDENCE-1917E738757A785A';

    @EngineeringElement {
        sourceId = "EVIDENCE-284E0CF1ECA34386";
        conceptKind = "engineering_extension";
    }
    attribute 'EVIDENCE-284E0CF1ECA34386';

    @EngineeringElement {
        sourceId = "EVIDENCE-2B3244426BADB307";
        conceptKind = "engineering_extension";
    }
    attribute 'EVIDENCE-2B3244426BADB307';

    @EngineeringElement {
        sourceId = "EVIDENCE-2FEB9A663BE8BB40";
        conceptKind = "engineering_extension";
    }
    attribute 'EVIDENCE-2FEB9A663BE8BB40';

    @EngineeringElement {
        sourceId = "EVIDENCE-35E14AFEA404A519";
        conceptKind = "engineering_extension";
    }
    attribute 'EVIDENCE-35E14AFEA404A519';

    @EngineeringElement {
        sourceId = "EVIDENCE-3A6E63912254FAD0";
        conceptKind = "engineering_extension";
    }
    attribute 'EVIDENCE-3A6E63912254FAD0';

    @EngineeringElement {
        sourceId = "EVIDENCE-4D99E9EDAD5BA44A";
        conceptKind = "engineering_extension";
    }
    attribute 'EVIDENCE-4D99E9EDAD5BA44A';

    @EngineeringElement {
        sourceId = "EVIDENCE-50D15D4C9AB1DB2D";
        conceptKind = "engineering_extension";
    }
    attribute 'EVIDENCE-50D15D4C9AB1DB2D';

    @EngineeringElement {
        sourceId = "EVIDENCE-551F4DE610C9CAFC";
        conceptKind = "engineering_extension";
    }
    attribute 'EVIDENCE-551F4DE610C9CAFC';

    @EngineeringElement {
        sourceId = "EVIDENCE-5737A7EFE782046F";
        conceptKind = "engineering_extension";
    }
    attribute 'EVIDENCE-5737A7EFE782046F';

    @EngineeringElement {
        sourceId = "EVIDENCE-5B24EBE43267766E";
        conceptKind = "engineering_extension";
    }
    attribute 'EVIDENCE-5B24EBE43267766E';

    @EngineeringElement {
        sourceId = "EVIDENCE-66B041C6F576A06A";
        conceptKind = "engineering_extension";
    }
    attribute 'EVIDENCE-66B041C6F576A06A';

    @EngineeringElement {
        sourceId = "EVIDENCE-6928AC0C3411FE08";
        conceptKind = "engineering_extension";
    }
    attribute 'EVIDENCE-6928AC0C3411FE08';

    @EngineeringElement {
        sourceId = "EVIDENCE-6B7FE0DF9B683DC1";
        conceptKind = "engineering_extension";
    }
    attribute 'EVIDENCE-6B7FE0DF9B683DC1';

    @EngineeringElement {
        sourceId = "EVIDENCE-6BBB7AFFBF9F9DA5";
        conceptKind = "engineering_extension";
    }
    attribute 'EVIDENCE-6BBB7AFFBF9F9DA5';

    @EngineeringElement {
        sourceId = "EVIDENCE-6BCC912C0645F2AA";
        conceptKind = "engineering_extension";
    }
    attribute 'EVIDENCE-6BCC912C0645F2AA';

    @EngineeringElement {
        sourceId = "EVIDENCE-6C4679BF918776C6";
        conceptKind = "engineering_extension";
    }
    attribute 'EVIDENCE-6C4679BF918776C6';

    @EngineeringElement {
        sourceId = "EVIDENCE-736EEE7AA476C443";
        conceptKind = "engineering_extension";
    }
    attribute 'EVIDENCE-736EEE7AA476C443';

    @EngineeringElement {
        sourceId = "EVIDENCE-73A27A3950E0B1C9";
        conceptKind = "engineering_extension";
    }
    attribute 'EVIDENCE-73A27A3950E0B1C9';

    @EngineeringElement {
        sourceId = "EVIDENCE-75E4A17E65527A92";
        conceptKind = "engineering_extension";
    }
    attribute 'EVIDENCE-75E4A17E65527A92';

    @EngineeringElement {
        sourceId = "EVIDENCE-767877C1DB0359C1";
        conceptKind = "engineering_extension";
    }
    attribute 'EVIDENCE-767877C1DB0359C1';

    @EngineeringElement {
        sourceId = "EVIDENCE-84CBAB3DDD7C7E99";
        conceptKind = "engineering_extension";
    }
    attribute 'EVIDENCE-84CBAB3DDD7C7E99';

    @EngineeringElement {
        sourceId = "EVIDENCE-878D7ED7B6546831";
        conceptKind = "engineering_extension";
    }
    attribute 'EVIDENCE-878D7ED7B6546831';

    @EngineeringElement {
        sourceId = "EVIDENCE-8BB3EFF8BF7142B1";
        conceptKind = "engineering_extension";
    }
    attribute 'EVIDENCE-8BB3EFF8BF7142B1';

    @EngineeringElement {
        sourceId = "EVIDENCE-92470BC7680EBBEE";
        conceptKind = "engineering_extension";
    }
    attribute 'EVIDENCE-92470BC7680EBBEE';

    @EngineeringElement {
        sourceId = "EVIDENCE-96582C66B25536A4";
        conceptKind = "engineering_extension";
    }
    attribute 'EVIDENCE-96582C66B25536A4';

    @EngineeringElement {
        sourceId = "EVIDENCE-99092EBB456C6CCB";
        conceptKind = "engineering_extension";
    }
    attribute 'EVIDENCE-99092EBB456C6CCB';

    @EngineeringElement {
        sourceId = "EVIDENCE-997EC681A30C2B49";
        conceptKind = "engineering_extension";
    }
    attribute 'EVIDENCE-997EC681A30C2B49';

    @EngineeringElement {
        sourceId = "EVIDENCE-9ACEDAF089A938DC";
        conceptKind = "engineering_extension";
    }
    attribute 'EVIDENCE-9ACEDAF089A938DC';

    @EngineeringElement {
        sourceId = "EVIDENCE-A645B1E41E123F73";
        conceptKind = "engineering_extension";
    }
    attribute 'EVIDENCE-A645B1E41E123F73';

    @EngineeringElement {
        sourceId = "EVIDENCE-A6A0EBB716704395";
        conceptKind = "engineering_extension";
    }
    attribute 'EVIDENCE-A6A0EBB716704395';

    @EngineeringElement {
        sourceId = "EVIDENCE-AAE3B473B9CCACAC";
        conceptKind = "engineering_extension";
    }
    attribute 'EVIDENCE-AAE3B473B9CCACAC';

    @EngineeringElement {
        sourceId = "EVIDENCE-AE339B843F8CBFA7";
        conceptKind = "engineering_extension";
    }
    attribute 'EVIDENCE-AE339B843F8CBFA7';

    @EngineeringElement {
        sourceId = "EVIDENCE-D1A0C0EF613B1206";
        conceptKind = "engineering_extension";
    }
    attribute 'EVIDENCE-D1A0C0EF613B1206';

    @EngineeringElement {
        sourceId = "EVIDENCE-D463F454D822F456";
        conceptKind = "engineering_extension";
    }
    attribute 'EVIDENCE-D463F454D822F456';

    @EngineeringElement {
        sourceId = "EVIDENCE-D5906DEC190EAB1E";
        conceptKind = "engineering_extension";
    }
    attribute 'EVIDENCE-D5906DEC190EAB1E';

    @EngineeringElement {
        sourceId = "EVIDENCE-D7B5DCFB30CF6720";
        conceptKind = "engineering_extension";
    }
    attribute 'EVIDENCE-D7B5DCFB30CF6720';

    @EngineeringElement {
        sourceId = "EVIDENCE-EF5710F27BBD8EC7";
        conceptKind = "engineering_extension";
    }
    attribute 'EVIDENCE-EF5710F27BBD8EC7';

    @EngineeringElement {
        sourceId = "EVT-ARTIFACT-GENERATED";
        conceptKind = "event_definition";
    }
    event occurrence 'EVT-ARTIFACT-GENERATED' : EngineeringEvent;

    @EngineeringElement {
        sourceId = "EVT-CONTRACT-DIFF-REQUESTED";
        conceptKind = "event_definition";
    }
    event occurrence 'EVT-CONTRACT-DIFF-REQUESTED' : EngineeringEvent;

    @EngineeringElement {
        sourceId = "EVT-DEPENDENCY-BUMP-REQUESTED";
        conceptKind = "event_definition";
    }
    event occurrence 'EVT-DEPENDENCY-BUMP-REQUESTED' : EngineeringEvent;

    @EngineeringElement {
        sourceId = "EVT-ELECTRONICS-CHECK-REQUESTED";
        conceptKind = "event_definition";
    }
    event occurrence 'EVT-ELECTRONICS-CHECK-REQUESTED' : EngineeringEvent;

    @EngineeringElement {
        sourceId = "EVT-ELECTRONICS-OUTPUT-REQUESTED";
        conceptKind = "event_definition";
    }
    event occurrence 'EVT-ELECTRONICS-OUTPUT-REQUESTED' : EngineeringEvent;

    @EngineeringElement {
        sourceId = "EVT-EXAMPLE-VALIDATION-REQUESTED";
        conceptKind = "event_definition";
    }
    event occurrence 'EVT-EXAMPLE-VALIDATION-REQUESTED' : EngineeringEvent;

    @EngineeringElement {
        sourceId = "EVT-GENERATION-RUN-REQUESTED";
        conceptKind = "event_definition";
    }
    event occurrence 'EVT-GENERATION-RUN-REQUESTED' : EngineeringEvent;

    @EngineeringElement {
        sourceId = "EVT-GO-API-CALL-RECEIVED";
        conceptKind = "engineering_extension";
    }
    attribute 'EVT-GO-API-CALL-RECEIVED';

    @EngineeringElement {
        sourceId = "EVT-GO-BUNDLE-LOAD-FAILED";
        conceptKind = "event_definition";
    }
    event occurrence 'EVT-GO-BUNDLE-LOAD-FAILED' : EngineeringEvent;

    @EngineeringElement {
        sourceId = "EVT-GO-BUNDLE-LOADED";
        conceptKind = "event_definition";
    }
    event occurrence 'EVT-GO-BUNDLE-LOADED' : EngineeringEvent;

    @EngineeringElement {
        sourceId = "EVT-HEALTH-CHECK-REQUESTED";
        conceptKind = "event_definition";
    }
    event occurrence 'EVT-HEALTH-CHECK-REQUESTED' : EngineeringEvent;

    @EngineeringElement {
        sourceId = "EVT-HEALTH-SCAN-REQUESTED";
        conceptKind = "event_definition";
    }
    event occurrence 'EVT-HEALTH-SCAN-REQUESTED' : EngineeringEvent;

    @EngineeringElement {
        sourceId = "EVT-LINK-ADD-REQUESTED";
        conceptKind = "event_definition";
    }
    event occurrence 'EVT-LINK-ADD-REQUESTED' : EngineeringEvent;

    @EngineeringElement {
        sourceId = "EVT-LINK-REVIEW-REQUESTED";
        conceptKind = "event_definition";
    }
    event occurrence 'EVT-LINK-REVIEW-REQUESTED' : EngineeringEvent;

    @EngineeringElement {
        sourceId = "EVT-MCP-TOOL-CALL-RECEIVED";
        conceptKind = "event_definition";
    }
    event occurrence 'EVT-MCP-TOOL-CALL-RECEIVED' : EngineeringEvent;

    @EngineeringElement {
        sourceId = "EVT-MODEL-CHECK-REQUESTED";
        conceptKind = "event_definition";
    }
    event occurrence 'EVT-MODEL-CHECK-REQUESTED' : EngineeringEvent;

    @EngineeringElement {
        sourceId = "EVT-MODEL-UPDATED";
        conceptKind = "event_definition";
    }
    event occurrence 'EVT-MODEL-UPDATED' : EngineeringEvent;

    @EngineeringElement {
        sourceId = "EVT-RELEASE-CHECK-REQUESTED";
        conceptKind = "event_definition";
    }
    event occurrence 'EVT-RELEASE-CHECK-REQUESTED' : EngineeringEvent;

    @EngineeringElement {
        sourceId = "EVT-REQUIREMENTS-CANDIDATE-VALIDATED";
        conceptKind = "event_definition";
    }
    event occurrence 'EVT-REQUIREMENTS-CANDIDATE-VALIDATED' : EngineeringEvent;

    @EngineeringElement {
        sourceId = "EVT-REQUIREMENTS-DELTA-APPLY-REQUESTED";
        conceptKind = "event_definition";
    }
    event occurrence 'EVT-REQUIREMENTS-DELTA-APPLY-REQUESTED' : EngineeringEvent;

    @EngineeringElement {
        sourceId = "EVT-REQUIREMENTS-DELTA-RECEIVED";
        conceptKind = "event_definition";
    }
    event occurrence 'EVT-REQUIREMENTS-DELTA-RECEIVED' : EngineeringEvent;

    @EngineeringElement {
        sourceId = "EVT-REQUIREMENTS-LOCK-CHANGED-BY-OTHER-RUN";
        conceptKind = "event_definition";
    }
    event occurrence 'EVT-REQUIREMENTS-LOCK-CHANGED-BY-OTHER-RUN' : EngineeringEvent;

    @EngineeringElement {
        sourceId = "EVT-SPEC-DELTA-REQUESTED";
        conceptKind = "event_definition";
    }
    event occurrence 'EVT-SPEC-DELTA-REQUESTED' : EngineeringEvent;

    @EngineeringElement {
        sourceId = "EVT-STATUS-SUGGEST-REQUESTED";
        conceptKind = "event_definition";
    }
    event occurrence 'EVT-STATUS-SUGGEST-REQUESTED' : EngineeringEvent;

    @EngineeringElement {
        sourceId = "EVT-VALIDATION-FAILED";
        conceptKind = "event_definition";
    }
    event occurrence 'EVT-VALIDATION-FAILED' : EngineeringEvent;

    @EngineeringElement {
        sourceId = "EVT-VALIDATION-PASSED";
        conceptKind = "event_definition";
    }
    event occurrence 'EVT-VALIDATION-PASSED' : EngineeringEvent;

    @EngineeringElement {
        sourceId = "EVT-WORKSPACE-STAGING-REQUESTED";
        conceptKind = "event_definition";
    }
    event occurrence 'EVT-WORKSPACE-STAGING-REQUESTED' : EngineeringEvent;

    @EngineeringElement {
        sourceId = "EVT-WORKSPACE-SYNC-REQUESTED";
        conceptKind = "event_definition";
    }
    event occurrence 'EVT-WORKSPACE-SYNC-REQUESTED' : EngineeringEvent;

    @EngineeringElement {
        sourceId = "EXTENSION-9AF6071DD4978062";
        conceptKind = "engineering_extension";
    }
    attribute 'EXTENSION-9AF6071DD4978062';

    @EngineeringElement {
        sourceId = "FEAT-ARCHITECTURE-DECISION-RECORDS";
        conceptKind = "engineering_extension";
    }
    attribute 'FEAT-ARCHITECTURE-DECISION-RECORDS';

    @EngineeringElement {
        sourceId = "FEAT-DO178C-DAL-C-READINESS";
        conceptKind = "engineering_extension";
    }
    attribute 'FEAT-DO178C-DAL-C-READINESS';

    @EngineeringElement {
        sourceId = "FEAT-GEMARA-EXPORT";
        conceptKind = "engineering_extension";
    }
    attribute 'FEAT-GEMARA-EXPORT';

    @EngineeringElement {
        sourceId = "FEAT-HARDWARE-INTERFACES";
        conceptKind = "engineering_extension";
    }
    attribute 'FEAT-HARDWARE-INTERFACES';

    @EngineeringElement {
        sourceId = "FEAT-MCP-SERVER";
        conceptKind = "engineering_extension";
    }
    attribute 'FEAT-MCP-SERVER';

    @EngineeringElement {
        sourceId = "FEAT-MODEL-WORKSPACE-REPLACEMENT";
        conceptKind = "engineering_extension";
    }
    attribute 'FEAT-MODEL-WORKSPACE-REPLACEMENT';

    @EngineeringElement {
        sourceId = "FEAT-NAF-EXPORT";
        conceptKind = "engineering_extension";
    }
    attribute 'FEAT-NAF-EXPORT';

    @EngineeringElement {
        sourceId = "FEAT-NAF-PROFILE";
        conceptKind = "engineering_extension";
    }
    attribute 'FEAT-NAF-PROFILE';

    @EngineeringElement {
        sourceId = "FEAT-SIX-VIEW-OUTPUT";
        conceptKind = "engineering_extension";
    }
    attribute 'FEAT-SIX-VIEW-OUTPUT';

    @EngineeringElement {
        sourceId = "FEAT-STRUCTURIZR-EXPORT";
        conceptKind = "engineering_extension";
    }
    attribute 'FEAT-STRUCTURIZR-EXPORT';

    @EngineeringElement {
        sourceId = "FEAT-SYSML-EXPORT";
        conceptKind = "engineering_extension";
    }
    attribute 'FEAT-SYSML-EXPORT';

    @EngineeringElement {
        sourceId = "FEAT-SYSTEM-COMPOSITION";
        conceptKind = "engineering_extension";
    }
    attribute 'FEAT-SYSTEM-COMPOSITION';

    @EngineeringElement {
        sourceId = "FEAT-THREAT-EXPORT";
        conceptKind = "engineering_extension";
    }
    attribute 'FEAT-THREAT-EXPORT';

    @EngineeringElement {
        sourceId = "FEAT-TRACEABILITY-EXPORT";
        conceptKind = "engineering_extension";
    }
    attribute 'FEAT-TRACEABILITY-EXPORT';

    @EngineeringElement {
        sourceId = "FG-ARTIFACT-GENERATION";
        conceptKind = "part_definition";
    }
    part def 'FG-ARTIFACT-GENERATION';

    @EngineeringElement {
        sourceId = "FG-MCP-INTEGRATION";
        conceptKind = "part_definition";
    }
    part def 'FG-MCP-INTEGRATION';

    @EngineeringElement {
        sourceId = "FG-MODEL-AUTHORING";
        conceptKind = "part_definition";
    }
    part def 'FG-MODEL-AUTHORING';

    @EngineeringElement {
        sourceId = "FG-TRACEABILITY-COMPLIANCE";
        conceptKind = "part_definition";
    }
    part def 'FG-TRACEABILITY-COMPLIANCE';

    @EngineeringElement {
        sourceId = "FG-VALIDATION-ANALYSIS";
        conceptKind = "part_definition";
    }
    part def 'FG-VALIDATION-ANALYSIS';

    @EngineeringElement {
        sourceId = "FLOW-ARTIFACT-EXPORT";
        conceptKind = "action_definition";
    }
    action def 'FLOW-ARTIFACT-EXPORT' {
        inout item 'item_DO_ARCHITECTURE_MODEL' : 'DO-ARCHITECTURE-MODEL';
        inout item 'item_DO_GEMARA_DOCUMENTS' : 'DO-GEMARA-DOCUMENTS';
        inout item 'item_DO_PROCESS_PROJECTION' : 'DO-PROCESS-PROJECTION';
        inout item 'item_DO_LOBSTER_ACTIVITY' : 'DO-LOBSTER-ACTIVITY';
        inout item 'item_DO_OSCAL_DOCUMENTS' : 'DO-OSCAL-DOCUMENTS';
        inout item 'item_DO_AIRBORNE_READINESS_PACKAGE' : 'DO-AIRBORNE-READINESS-PACKAGE';
        inout item 'item_DO_VIEW_DIAGRAM' : 'DO-VIEW-DIAGRAM';
        inout item 'item_DO_REQUIREMENTS_DELTA' : 'DO-REQUIREMENTS-DELTA';
        inout item 'item_DO_REQUIREMENTS_DOCUMENT' : 'DO-REQUIREMENTS-DOCUMENT';
        inout item 'item_DO_THREAT_DRAGON_JSON' : 'DO-THREAT-DRAGON-JSON';
        inout item 'item_DO_OPEN_OTM_JSON' : 'DO-OPEN-OTM-JSON';
        inout item 'item_DO_STRUCTURIZR_DSL' : 'DO-STRUCTURIZR-DSL';
        inout item 'item_DO_SYSML_V2_MODEL' : 'DO-SYSML-V2-MODEL';
        inout item 'item_DO_QUINT_SPECIFICATION' : 'DO-QUINT-SPECIFICATION';
        inout item 'item_DO_KANI_RUN_RECORD' : 'DO-KANI-RUN-RECORD';
        inout item 'item_DO_HEALTH_REPORT' : 'DO-HEALTH-REPORT';
        inout item 'item_DO_NAF_V4_ARCHITECTURE' : 'DO-NAF-V4-ARCHITECTURE';
        inout item 'item_DO_TRLC_REQUIREMENTS' : 'DO-TRLC-REQUIREMENTS';
        inout item 'item_DO_TRACE_MATRIX' : 'DO-TRACE-MATRIX';
    }

    @EngineeringElement {
        sourceId = "FLOW-DEPENDENCY-BUMP";
        conceptKind = "action_definition";
    }
    action def 'FLOW-DEPENDENCY-BUMP' {
        inout item 'item_DO_ARCHITECTURE_MODEL' : 'DO-ARCHITECTURE-MODEL';
    }

    @EngineeringElement {
        sourceId = "FLOW-ELECTRONICS-CHECK";
        conceptKind = "action_definition";
    }
    action def 'FLOW-ELECTRONICS-CHECK' {
        inout item 'item_DO_ARCHITECTURE_MODEL' : 'DO-ARCHITECTURE-MODEL';
        inout item 'item_DO_KICAD_DESIGN' : 'DO-KICAD-DESIGN';
        inout item 'item_DO_MODEL_DIAGNOSTICS' : 'DO-MODEL-DIAGNOSTICS';
    }

    @EngineeringElement {
        sourceId = "FLOW-ELECTRONICS-OUTPUTS";
        conceptKind = "action_definition";
    }
    action def 'FLOW-ELECTRONICS-OUTPUTS' {
        inout item 'item_DO_ARCHITECTURE_MODEL' : 'DO-ARCHITECTURE-MODEL';
        inout item 'item_DO_KICAD_DESIGN' : 'DO-KICAD-DESIGN';
    }

    @EngineeringElement {
        sourceId = "FLOW-ENGINE-INTEGRATIONS";
        conceptKind = "action_definition";
    }
    action def 'FLOW-ENGINE-INTEGRATIONS' {
        inout item 'item_DO_ARCHITECTURE_DOCUMENT' : 'DO-ARCHITECTURE-DOCUMENT';
        inout item 'item_DO_CODE_DECLARATIONS' : 'DO-CODE-DECLARATIONS';
        inout item 'item_DO_COMPOSITION_RESULT' : 'DO-COMPOSITION-RESULT';
        inout item 'item_DO_LOBSTER_ACTIVITY' : 'DO-LOBSTER-ACTIVITY';
        inout item 'item_DO_MODEL_BUNDLE' : 'DO-MODEL-BUNDLE';
        inout item 'item_DO_MODEL_DIAGNOSTICS' : 'DO-MODEL-DIAGNOSTICS';
        inout item 'item_DO_MODEL_MODULE_ARCHIVE' : 'DO-MODEL-MODULE-ARCHIVE';
        inout item 'item_DO_NAF_V4_ARCHITECTURE' : 'DO-NAF-V4-ARCHITECTURE';
        inout item 'item_DO_OPEN_OTM_JSON' : 'DO-OPEN-OTM-JSON';
        inout item 'item_DO_STRUCTURIZR_DSL' : 'DO-STRUCTURIZR-DSL';
        inout item 'item_DO_SYSML_V2_MODEL' : 'DO-SYSML-V2-MODEL';
        inout item 'item_DO_THREAT_DRAGON_JSON' : 'DO-THREAT-DRAGON-JSON';
        inout item 'item_DO_TRLC_REQUIREMENTS' : 'DO-TRLC-REQUIREMENTS';
        inout item 'item_DO_VIEW_PROJECTION' : 'DO-VIEW-PROJECTION';
    }

    @EngineeringElement {
        sourceId = "FLOW-EXAMPLE-VALIDATION";
        conceptKind = "action_definition";
    }
    action def 'FLOW-EXAMPLE-VALIDATION' {
        inout item 'item_DO_ARCHITECTURE_MODEL' : 'DO-ARCHITECTURE-MODEL';
    }

    @EngineeringElement {
        sourceId = "FLOW-GO-COMPARE-REVISIONS";
        conceptKind = "action_definition";
    }
    action def 'FLOW-GO-COMPARE-REVISIONS' {
        inout item 'item_DO_MODEL_BUNDLE' : 'DO-MODEL-BUNDLE';
        inout item 'item_DO_ENTITY_INDEX' : 'DO-ENTITY-INDEX';
        inout item 'item_DO_MODEL_DIFF' : 'DO-MODEL-DIFF';
    }

    @EngineeringElement {
        sourceId = "FLOW-GO-COMPOSE-AND-LINK";
        conceptKind = "action_definition";
    }
    action def 'FLOW-GO-COMPOSE-AND-LINK' {
        inout item 'item_DO_MODEL_BUNDLE' : 'DO-MODEL-BUNDLE';
        inout item 'item_DO_COMPOSITION_RESULT' : 'DO-COMPOSITION-RESULT';
        inout item 'item_DO_CONTRACT_ITEMS' : 'DO-CONTRACT-ITEMS';
        inout item 'item_DO_REQUIREMENT_LINK_STATUS' : 'DO-REQUIREMENT-LINK-STATUS';
        inout item 'item_DO_LINK_USE' : 'DO-LINK-USE';
        inout item 'item_DO_PROCESS_PROJECTION' : 'DO-PROCESS-PROJECTION';
    }

    @EngineeringElement {
        sourceId = "FLOW-GO-LOOK-UP-CODE";
        conceptKind = "action_definition";
    }
    action def 'FLOW-GO-LOOK-UP-CODE' {
        inout item 'item_DO_MODEL_BUNDLE' : 'DO-MODEL-BUNDLE';
        inout item 'item_DO_CODE_DECLARATIONS' : 'DO-CODE-DECLARATIONS';
    }

    @EngineeringElement {
        sourceId = "FLOW-GO-READ-MODEL";
        conceptKind = "action_definition";
    }
    action def 'FLOW-GO-READ-MODEL' {
        inout item 'item_DO_MODEL_BUNDLE' : 'DO-MODEL-BUNDLE';
        inout item 'item_DO_MODEL_DIAGNOSTICS' : 'DO-MODEL-DIAGNOSTICS';
        inout item 'item_DO_ENTITY_INDEX' : 'DO-ENTITY-INDEX';
        inout item 'item_DO_TRACE_MATRIX' : 'DO-TRACE-MATRIX';
        inout item 'item_DO_CATALOG_USAGE' : 'DO-CATALOG-USAGE';
    }

    @EngineeringElement {
        sourceId = "FLOW-HEALTH-CHECK";
        conceptKind = "action_definition";
    }
    action def 'FLOW-HEALTH-CHECK' {
        inout item 'item_DO_HEALTH_REPORT' : 'DO-HEALTH-REPORT';
    }

    @EngineeringElement {
        sourceId = "FLOW-HEALTH-SCAN";
        conceptKind = "action_definition";
    }
    action def 'FLOW-HEALTH-SCAN' {
        inout item 'item_DO_HEALTH_REPORT' : 'DO-HEALTH-REPORT';
    }

    @EngineeringElement {
        sourceId = "FLOW-LINK-REVIEW";
        conceptKind = "action_definition";
    }
    action def 'FLOW-LINK-REVIEW' {
        inout item 'item_DO_ARCHITECTURE_MODEL' : 'DO-ARCHITECTURE-MODEL';
    }

    @EngineeringElement {
        sourceId = "FLOW-MCP-TOOL-CALL";
        conceptKind = "action_definition";
    }
    action def 'FLOW-MCP-TOOL-CALL' {
        inout item 'item_DO_ARCHITECTURE_MODEL' : 'DO-ARCHITECTURE-MODEL';
        inout item 'item_DO_MODEL_AUTHORING_CONTRACT' : 'DO-MODEL-AUTHORING-CONTRACT';
        inout item 'item_DO_MCP_TOOL_RESULT' : 'DO-MCP-TOOL-RESULT';
    }

    @EngineeringElement {
        sourceId = "FLOW-MODEL-CHANGE-TO-VERIFIED-ARTIFACTS";
        conceptKind = "action_definition";
    }
    action def 'FLOW-MODEL-CHANGE-TO-VERIFIED-ARTIFACTS' {
        inout item 'item_DO_ARCHITECTURE_MODEL' : 'DO-ARCHITECTURE-MODEL';
        inout item 'item_DO_MCP_TOOL_RESULT' : 'DO-MCP-TOOL-RESULT';
        inout item 'item_DO_STRUCTURIZR_DSL' : 'DO-STRUCTURIZR-DSL';
        inout item 'item_DO_THREAT_DRAGON_JSON' : 'DO-THREAT-DRAGON-JSON';
    }

    @EngineeringElement {
        sourceId = "FLOW-MODEL-CHECK";
        conceptKind = "action_definition";
    }
    action def 'FLOW-MODEL-CHECK' {
        inout item 'item_DO_ARCHITECTURE_MODEL' : 'DO-ARCHITECTURE-MODEL';
        inout item 'item_DO_CANONICAL_SEMANTIC_MODEL' : 'DO-CANONICAL-SEMANTIC-MODEL';
        inout item 'item_DO_MODEL_DIAGNOSTICS' : 'DO-MODEL-DIAGNOSTICS';
    }

    @EngineeringElement {
        sourceId = "FLOW-REQUIREMENTS-DELTA-TO-CANONICAL";
        conceptKind = "action_definition";
    }
    action def 'FLOW-REQUIREMENTS-DELTA-TO-CANONICAL' {
        inout item 'item_DO_REQUIREMENTS_DELTA' : 'DO-REQUIREMENTS-DELTA';
        inout item 'item_DO_REQUIREMENTS_DOCUMENT' : 'DO-REQUIREMENTS-DOCUMENT';
        inout item 'item_DO_ARCHITECTURE_MODEL' : 'DO-ARCHITECTURE-MODEL';
        inout item 'item_DO_REQUIREMENTS_DIFF' : 'DO-REQUIREMENTS-DIFF';
    }

    @EngineeringElement {
        sourceId = "FLOW-SPEC-DELTA";
        conceptKind = "action_definition";
    }
    action def 'FLOW-SPEC-DELTA' {
        inout item 'item_DO_REQUIREMENTS_DOCUMENT' : 'DO-REQUIREMENTS-DOCUMENT';
    }

    @EngineeringElement {
        sourceId = "FLOW-WORKSPACE-SYNC";
        conceptKind = "action_definition";
    }
    action def 'FLOW-WORKSPACE-SYNC' {
        inout item 'item_DO_ARCHITECTURE_MODEL' : 'DO-ARCHITECTURE-MODEL';
    }

    @EngineeringElement {
        sourceId = "FU-AIRBORNE-ASSURANCE-EXPORTER";
        conceptKind = "part_usage";
    }
    part 'FU-AIRBORNE-ASSURANCE-EXPORTER' : EngineeringPart;

    @EngineeringElement {
        sourceId = "FU-ALLOCATION-TRACE";
        conceptKind = "part_usage";
    }
    part 'FU-ALLOCATION-TRACE' : EngineeringPart;

    @EngineeringElement {
        sourceId = "FU-ASCIIDOC-GENERATOR";
        conceptKind = "part_usage";
    }
    part 'FU-ASCIIDOC-GENERATOR' : EngineeringPart;

    @EngineeringElement {
        sourceId = "FU-CLI-ORCHESTRATION";
        conceptKind = "part_usage";
    }
    part 'FU-CLI-ORCHESTRATION' : EngineeringPart;

    @EngineeringElement {
        sourceId = "FU-CODE-HEALTH";
        conceptKind = "part_usage";
    }
    part 'FU-CODE-HEALTH' : EngineeringPart;

    @EngineeringElement {
        sourceId = "FU-CODEMAP-INFERENCE";
        conceptKind = "part_usage";
    }
    part 'FU-CODEMAP-INFERENCE' : EngineeringPart;

    @EngineeringElement {
        sourceId = "FU-ELECTRONICS-CHECKS";
        conceptKind = "part_usage";
    }
    part 'FU-ELECTRONICS-CHECKS' : EngineeringPart;

    @EngineeringElement {
        sourceId = "FU-GEMARA-EXPORTER";
        conceptKind = "part_usage";
    }
    part 'FU-GEMARA-EXPORTER' : EngineeringPart;

    @EngineeringElement {
        sourceId = "FU-LOBSTER-EXPORTER";
        conceptKind = "part_usage";
    }
    part 'FU-LOBSTER-EXPORTER' : EngineeringPart;

    @EngineeringElement {
        sourceId = "FU-MCP-SERVER";
        conceptKind = "part_usage";
    }
    part 'FU-MCP-SERVER' : EngineeringPart;

    @EngineeringElement {
        sourceId = "FU-MODEL-CHANGE";
        conceptKind = "part_usage";
    }
    part 'FU-MODEL-CHANGE' : EngineeringPart;

    @EngineeringElement {
        sourceId = "FU-MODEL-LOADER";
        conceptKind = "part_usage";
    }
    part 'FU-MODEL-LOADER' : EngineeringPart;

    @EngineeringElement {
        sourceId = "FU-NAF-EXPORTER";
        conceptKind = "part_usage";
    }
    part 'FU-NAF-EXPORTER' : EngineeringPart;

    @EngineeringElement {
        sourceId = "FU-OSCAL-EXPORTER";
        conceptKind = "part_usage";
    }
    part 'FU-OSCAL-EXPORTER' : EngineeringPart;

    @EngineeringElement {
        sourceId = "FU-PROCESS-EXPORTER";
        conceptKind = "part_usage";
    }
    part 'FU-PROCESS-EXPORTER' : EngineeringPart;

    @EngineeringElement {
        sourceId = "FU-QUINT-EXPORTER";
        conceptKind = "part_usage";
    }
    part 'FU-QUINT-EXPORTER' : EngineeringPart;

    @EngineeringElement {
        sourceId = "FU-STRUCTURIZR-EXPORTER";
        conceptKind = "part_usage";
    }
    part 'FU-STRUCTURIZR-EXPORTER' : EngineeringPart;

    @EngineeringElement {
        sourceId = "FU-SYSML-EXPORTER";
        conceptKind = "part_usage";
    }
    part 'FU-SYSML-EXPORTER' : EngineeringPart;

    @EngineeringElement {
        sourceId = "FU-SYSTEM-COMPOSITION";
        conceptKind = "part_usage";
    }
    part 'FU-SYSTEM-COMPOSITION' : EngineeringPart;

    @EngineeringElement {
        sourceId = "FU-THREAT-EXPORTER";
        conceptKind = "part_usage";
    }
    part 'FU-THREAT-EXPORTER' : EngineeringPart;

    @EngineeringElement {
        sourceId = "FU-TRLC-EXPORTER";
        conceptKind = "part_usage";
    }
    part 'FU-TRLC-EXPORTER' : EngineeringPart;

    @EngineeringElement {
        sourceId = "FU-VALIDATION-ENGINE";
        conceptKind = "part_usage";
    }
    part 'FU-VALIDATION-ENGINE' : EngineeringPart;

    @EngineeringElement {
        sourceId = "FU-VIEW-PROJECTION";
        conceptKind = "part_usage";
    }
    part 'FU-VIEW-PROJECTION' : EngineeringPart;

    @EngineeringElement {
        sourceId = "IF-CLI-ENGAIR";
        conceptKind = "interface_definition";
    }
    interface def 'IF-CLI-ENGAIR' {
        end port 'source' : EngineeringPort;
        end port 'target' : EngineeringPort;
        attribute 'protocol' : 'String' = "cli";
        attribute 'endpoint' : 'String' = "cmd/engair";
        attribute 'schemaRef' : 'String' = "internal/export/airborne/airborne_assurance.go";
    }

    @EngineeringElement {
        sourceId = "IF-CLI-ENGCHANGE";
        conceptKind = "interface_definition";
    }
    interface def 'IF-CLI-ENGCHANGE' {
        end port 'source' : EngineeringPort;
        end port 'target' : EngineeringPort;
        attribute 'protocol' : 'String' = "cli";
        attribute 'endpoint' : 'String' = "cmd/engchange";
        attribute 'schemaRef' : 'String' = "internal/reqdelta/requirements_delta.go";
    }

    @EngineeringElement {
        sourceId = "IF-CLI-ENGDOC";
        conceptKind = "interface_definition";
    }
    interface def 'IF-CLI-ENGDOC' {
        end port 'source' : EngineeringPort;
        end port 'target' : EngineeringPort;
        attribute 'protocol' : 'String' = "cli";
        attribute 'endpoint' : 'String' = "cmd/engdoc";
        attribute 'schemaRef' : 'String' = "cmd/engdoc/main.go";
    }

    @EngineeringElement {
        sourceId = "IF-CLI-ENGDRAGON";
        conceptKind = "interface_definition";
    }
    interface def 'IF-CLI-ENGDRAGON' {
        end port 'source' : EngineeringPort;
        end port 'target' : EngineeringPort;
        attribute 'protocol' : 'String' = "cli";
        attribute 'endpoint' : 'String' = "cmd/engdragon";
        attribute 'schemaRef' : 'String' = "internal/export/threatmodel/threat_model_export.go";
    }

    @EngineeringElement {
        sourceId = "IF-CLI-ENGGEMARA";
        conceptKind = "interface_definition";
    }
    interface def 'IF-CLI-ENGGEMARA' {
        end port 'source' : EngineeringPort;
        end port 'target' : EngineeringPort;
        attribute 'protocol' : 'String' = "cli";
        attribute 'endpoint' : 'String' = "cmd/enggemara";
        attribute 'schemaRef' : 'String' = "internal/export/gemara/gemara_export.go";
    }

    @EngineeringElement {
        sourceId = "IF-CLI-ENGHEALTH";
        conceptKind = "interface_definition";
    }
    interface def 'IF-CLI-ENGHEALTH' {
        end port 'source' : EngineeringPort;
        end port 'target' : EngineeringPort;
        attribute 'protocol' : 'String' = "cli";
        attribute 'endpoint' : 'String' = "cmd/enghealth";
        attribute 'schemaRef' : 'String' = "internal/health/types.go";
    }

    @EngineeringElement {
        sourceId = "IF-CLI-ENGKANI";
        conceptKind = "interface_definition";
    }
    interface def 'IF-CLI-ENGKANI' {
        end port 'source' : EngineeringPort;
        end port 'target' : EngineeringPort;
        attribute 'protocol' : 'String' = "cli";
        attribute 'endpoint' : 'String' = "cmd/engkani";
        attribute 'schemaRef' : 'String' = "internal/kani/results.go";
    }

    @EngineeringElement {
        sourceId = "IF-CLI-ENGKICAD";
        conceptKind = "interface_definition";
    }
    interface def 'IF-CLI-ENGKICAD' {
        end port 'source' : EngineeringPort;
        end port 'target' : EngineeringPort;
        attribute 'protocol' : 'String' = "cli";
        attribute 'endpoint' : 'String' = "cmd/engkicad";
        attribute 'schemaRef' : 'String' = "internal/model/schema/electronics.cue";
    }

    @EngineeringElement {
        sourceId = "IF-CLI-ENGLOBSTER";
        conceptKind = "interface_definition";
    }
    interface def 'IF-CLI-ENGLOBSTER' {
        end port 'source' : EngineeringPort;
        end port 'target' : EngineeringPort;
        attribute 'protocol' : 'String' = "cli";
        attribute 'endpoint' : 'String' = "cmd/englobster";
        attribute 'schemaRef' : 'String' = "internal/export/lobster/lobster_export.go";
    }

    @EngineeringElement {
        sourceId = "IF-CLI-ENGMCP";
        conceptKind = "interface_definition";
    }
    interface def 'IF-CLI-ENGMCP' {
        end port 'source' : EngineeringPort;
        end port 'target' : EngineeringPort;
        attribute 'protocol' : 'String' = "stdio-jsonrpc";
        attribute 'endpoint' : 'String' = "cmd/engmcp";
        attribute 'schemaRef' : 'String' = "internal/mcp/server.go";
    }

    @EngineeringElement {
        sourceId = "IF-CLI-ENGNAF";
        conceptKind = "interface_definition";
    }
    interface def 'IF-CLI-ENGNAF' {
        end port 'source' : EngineeringPort;
        end port 'target' : EngineeringPort;
        attribute 'protocol' : 'String' = "cli";
        attribute 'endpoint' : 'String' = "cmd/engnaf";
        attribute 'schemaRef' : 'String' = "internal/export/naf/naf_export.go";
    }

    @EngineeringElement {
        sourceId = "IF-CLI-ENGOSCAL";
        conceptKind = "interface_definition";
    }
    interface def 'IF-CLI-ENGOSCAL' {
        end port 'source' : EngineeringPort;
        end port 'target' : EngineeringPort;
        attribute 'protocol' : 'String' = "cli";
        attribute 'endpoint' : 'String' = "cmd/engoscal";
        attribute 'schemaRef' : 'String' = "internal/export/oscal/oscal_ssp.go";
    }

    @EngineeringElement {
        sourceId = "IF-CLI-ENGPROCESS";
        conceptKind = "interface_definition";
    }
    interface def 'IF-CLI-ENGPROCESS' {
        end port 'source' : EngineeringPort;
        end port 'target' : EngineeringPort;
        attribute 'protocol' : 'String' = "cli";
        attribute 'endpoint' : 'String' = "cmd/engprocess";
        attribute 'schemaRef' : 'String' = "internal/process/projection.go";
    }

    @EngineeringElement {
        sourceId = "IF-CLI-ENGQUINT";
        conceptKind = "interface_definition";
    }
    interface def 'IF-CLI-ENGQUINT' {
        end port 'source' : EngineeringPort;
        end port 'target' : EngineeringPort;
        attribute 'protocol' : 'String' = "cli";
        attribute 'endpoint' : 'String' = "cmd/engquint";
        attribute 'schemaRef' : 'String' = "internal/export/quint/quint_export.go";
    }

    @EngineeringElement {
        sourceId = "IF-CLI-ENGSPEC";
        conceptKind = "interface_definition";
    }
    interface def 'IF-CLI-ENGSPEC' {
        end port 'source' : EngineeringPort;
        end port 'target' : EngineeringPort;
        attribute 'protocol' : 'String' = "cli";
        attribute 'endpoint' : 'String' = "cmd/engspec";
        attribute 'schemaRef' : 'String' = "internal/reqdelta/spec_delta.go";
    }

    @EngineeringElement {
        sourceId = "IF-CLI-ENGSTRUCT";
        conceptKind = "interface_definition";
    }
    interface def 'IF-CLI-ENGSTRUCT' {
        end port 'source' : EngineeringPort;
        end port 'target' : EngineeringPort;
        attribute 'protocol' : 'String' = "cli";
        attribute 'endpoint' : 'String' = "cmd/engstruct";
        attribute 'schemaRef' : 'String' = "internal/export/structurizr/structurizr_export.go";
    }

    @EngineeringElement {
        sourceId = "IF-CLI-ENGSYSML";
        conceptKind = "interface_definition";
    }
    interface def 'IF-CLI-ENGSYSML' {
        end port 'source' : EngineeringPort;
        end port 'target' : EngineeringPort;
        attribute 'protocol' : 'String' = "cli";
        attribute 'endpoint' : 'String' = "cmd/engsysml";
        attribute 'schemaRef' : 'String' = "internal/export/sysml/sysml_export.go";
    }

    @EngineeringElement {
        sourceId = "IF-CLI-ENGTRACE";
        conceptKind = "interface_definition";
    }
    interface def 'IF-CLI-ENGTRACE' {
        end port 'source' : EngineeringPort;
        end port 'target' : EngineeringPort;
        attribute 'protocol' : 'String' = "cli";
        attribute 'endpoint' : 'String' = "cmd/engtrace";
        attribute 'schemaRef' : 'String' = "internal/trace/trace_matrix.go";
    }

    @EngineeringElement {
        sourceId = "IF-CLI-ENGTRLC";
        conceptKind = "interface_definition";
    }
    interface def 'IF-CLI-ENGTRLC' {
        end port 'source' : EngineeringPort;
        end port 'target' : EngineeringPort;
        attribute 'protocol' : 'String' = "cli";
        attribute 'endpoint' : 'String' = "cmd/engtrlc";
        attribute 'schemaRef' : 'String' = "internal/export/trlc/trlc_export.go";
    }

    @EngineeringElement {
        sourceId = "IF-CLI-ENGVIEW";
        conceptKind = "interface_definition";
    }
    interface def 'IF-CLI-ENGVIEW' {
        end port 'source' : EngineeringPort;
        end port 'target' : EngineeringPort;
        attribute 'protocol' : 'String' = "cli";
        attribute 'endpoint' : 'String' = "cmd/engview";
        attribute 'schemaRef' : 'String' = "internal/view/project.go";
    }

    @EngineeringElement {
        sourceId = "IF-CLI-ENGWS";
        conceptKind = "interface_definition";
    }
    interface def 'IF-CLI-ENGWS' {
        end port 'source' : EngineeringPort;
        end port 'target' : EngineeringPort;
        attribute 'protocol' : 'String' = "cli";
        attribute 'endpoint' : 'String' = "cmd/engws";
        attribute 'schemaRef' : 'String' = "internal/engws/cli.go";
    }

    @EngineeringElement {
        sourceId = "IF-CUE-OCI-REGISTRY-API";
        conceptKind = "interface_definition";
    }
    interface def 'IF-CUE-OCI-REGISTRY-API' {
        end port 'source' : EngineeringPort;
        end port 'target' : EngineeringPort;
        attribute 'protocol' : 'String' = "oci";
        attribute 'endpoint' : 'String' = "the registry named by the CUE registry configuration";
    }

    @EngineeringElement {
        sourceId = "IF-ENGFLOW-CHECK-WRAPPER-CLI";
        conceptKind = "interface_definition";
    }
    interface def 'IF-ENGFLOW-CHECK-WRAPPER-CLI' {
        end port 'source' : EngineeringPort;
        end port 'target' : EngineeringPort;
        attribute 'protocol' : 'String' = "cli";
        attribute 'endpoint' : 'String' = "node .github/engmod-check.mjs";
    }

    @EngineeringElement {
        sourceId = "IF-GO-CODE-LOOKUP";
        conceptKind = "interface_definition";
    }
    interface def 'IF-GO-CODE-LOOKUP' {
        end port 'source' : EngineeringPort;
        end port 'target' : EngineeringPort;
        attribute 'protocol' : 'String' = "go-library";
        attribute 'endpoint' : 'String' = "github.com/labeth/engineering-model-go";
        attribute 'schemaRef' : 'String' = "api_code.go";
    }

    @EngineeringElement {
        sourceId = "IF-GO-COMPOSITION";
        conceptKind = "interface_definition";
    }
    interface def 'IF-GO-COMPOSITION' {
        end port 'source' : EngineeringPort;
        end port 'target' : EngineeringPort;
        attribute 'protocol' : 'String' = "go-library";
        attribute 'endpoint' : 'String' = "github.com/labeth/engineering-model-go";
        attribute 'schemaRef' : 'String' = "api_composition.go";
    }

    @EngineeringElement {
        sourceId = "IF-GO-ENTITY-INDEX-DIFF";
        conceptKind = "interface_definition";
    }
    interface def 'IF-GO-ENTITY-INDEX-DIFF' {
        end port 'source' : EngineeringPort;
        end port 'target' : EngineeringPort;
        attribute 'protocol' : 'String' = "go-library";
        attribute 'endpoint' : 'String' = "github.com/labeth/engineering-model-go";
        attribute 'schemaRef' : 'String' = "api_diff.go";
    }

    @EngineeringElement {
        sourceId = "IF-GO-MODEL-LOADING";
        conceptKind = "interface_definition";
    }
    interface def 'IF-GO-MODEL-LOADING' {
        end port 'source' : EngineeringPort;
        end port 'target' : EngineeringPort;
        attribute 'protocol' : 'String' = "go-library";
        attribute 'endpoint' : 'String' = "github.com/labeth/engineering-model-go";
        attribute 'schemaRef' : 'String' = "model_api.go";
    }

    @EngineeringElement {
        sourceId = "IF-GO-MODEL-VALIDATION";
        conceptKind = "interface_definition";
    }
    interface def 'IF-GO-MODEL-VALIDATION' {
        end port 'source' : EngineeringPort;
        end port 'target' : EngineeringPort;
        attribute 'protocol' : 'String' = "go-library";
        attribute 'endpoint' : 'String' = "github.com/labeth/engineering-model-go";
        attribute 'schemaRef' : 'String' = "validate_api.go";
    }

    @EngineeringElement {
        sourceId = "IF-GO-PKG-ASCIIDOC";
        conceptKind = "interface_definition";
    }
    interface def 'IF-GO-PKG-ASCIIDOC' {
        end port 'source' : EngineeringPort;
        end port 'target' : EngineeringPort;
        attribute 'protocol' : 'String' = "go-package";
        attribute 'endpoint' : 'String' = "internal/asciidoc";
        attribute 'schemaRef' : 'String' = "internal/asciidoc/asciidoc.go";
    }

    @EngineeringElement {
        sourceId = "IF-GO-PKG-CODEMAP";
        conceptKind = "interface_definition";
    }
    interface def 'IF-GO-PKG-CODEMAP' {
        end port 'source' : EngineeringPort;
        end port 'target' : EngineeringPort;
        attribute 'protocol' : 'String' = "go-package";
        attribute 'endpoint' : 'String' = "internal/codemap";
        attribute 'schemaRef' : 'String' = "internal/codemap/declarations.go";
    }

    @EngineeringElement {
        sourceId = "IF-GO-PKG-COMPOSITION";
        conceptKind = "interface_definition";
    }
    interface def 'IF-GO-PKG-COMPOSITION' {
        end port 'source' : EngineeringPort;
        end port 'target' : EngineeringPort;
        attribute 'protocol' : 'String' = "go-package";
        attribute 'endpoint' : 'String' = "internal/composition";
        attribute 'schemaRef' : 'String' = "internal/composition/composition.go";
    }

    @EngineeringElement {
        sourceId = "IF-GO-PKG-MODEL";
        conceptKind = "interface_definition";
    }
    interface def 'IF-GO-PKG-MODEL' {
        end port 'source' : EngineeringPort;
        end port 'target' : EngineeringPort;
        attribute 'protocol' : 'String' = "go-package";
        attribute 'endpoint' : 'String' = "internal/model";
        attribute 'schemaRef' : 'String' = "internal/model/load.go";
    }

    @EngineeringElement {
        sourceId = "IF-GO-PKG-VALIDATE";
        conceptKind = "interface_definition";
    }
    interface def 'IF-GO-PKG-VALIDATE' {
        end port 'source' : EngineeringPort;
        end port 'target' : EngineeringPort;
        attribute 'protocol' : 'String' = "go-package";
        attribute 'endpoint' : 'String' = "internal/validate";
        attribute 'schemaRef' : 'String' = "internal/validate/validate.go";
    }

    @EngineeringElement {
        sourceId = "IF-GO-PKG-VIEW";
        conceptKind = "interface_definition";
    }
    interface def 'IF-GO-PKG-VIEW' {
        end port 'source' : EngineeringPort;
        end port 'target' : EngineeringPort;
        attribute 'protocol' : 'String' = "go-package";
        attribute 'endpoint' : 'String' = "internal/view";
        attribute 'schemaRef' : 'String' = "internal/view/project.go";
    }

    @EngineeringElement {
        sourceId = "IF-GO-PROCESS";
        conceptKind = "interface_definition";
    }
    interface def 'IF-GO-PROCESS' {
        end port 'source' : EngineeringPort;
        end port 'target' : EngineeringPort;
        attribute 'protocol' : 'String' = "go-library";
        attribute 'endpoint' : 'String' = "github.com/labeth/engineering-model-go";
        attribute 'schemaRef' : 'String' = "api_process.go";
    }

    @EngineeringElement {
        sourceId = "IF-GO-REQUIREMENT-LINKS";
        conceptKind = "interface_definition";
    }
    interface def 'IF-GO-REQUIREMENT-LINKS' {
        end port 'source' : EngineeringPort;
        end port 'target' : EngineeringPort;
        attribute 'protocol' : 'String' = "go-library";
        attribute 'endpoint' : 'String' = "github.com/labeth/engineering-model-go";
        attribute 'schemaRef' : 'String' = "api_reqlinks.go";
    }

    @EngineeringElement {
        sourceId = "IF-GO-TOOLCHAIN-CLI";
        conceptKind = "interface_definition";
    }
    interface def 'IF-GO-TOOLCHAIN-CLI' {
        end port 'source' : EngineeringPort;
        end port 'target' : EngineeringPort;
        attribute 'protocol' : 'String' = "cli";
        attribute 'endpoint' : 'String' = "go run, go env and go get";
    }

    @EngineeringElement {
        sourceId = "IF-GO-TRACE";
        conceptKind = "interface_definition";
    }
    interface def 'IF-GO-TRACE' {
        end port 'source' : EngineeringPort;
        end port 'target' : EngineeringPort;
        attribute 'protocol' : 'String' = "go-library";
        attribute 'endpoint' : 'String' = "github.com/labeth/engineering-model-go";
        attribute 'schemaRef' : 'String' = "api_trace.go";
    }

    @EngineeringElement {
        sourceId = "IF-LOBSTER-CLI";
        conceptKind = "interface_definition";
    }
    interface def 'IF-LOBSTER-CLI' {
        end port 'source' : EngineeringPort;
        end port 'target' : EngineeringPort;
        attribute 'protocol' : 'String' = "cli";
        attribute 'endpoint' : 'String' = "lobster tools";
    }

    @EngineeringElement {
        sourceId = "IF-NAF-V4-1-SPECIFICATION";
        conceptKind = "interface_definition";
    }
    interface def 'IF-NAF-V4-1-SPECIFICATION' {
        end port 'source' : EngineeringPort;
        end port 'target' : EngineeringPort;
        attribute 'protocol' : 'String' = "specification";
        attribute 'endpoint' : 'String' = "NATO Architecture Framework v4.1 viewpoints and products";
    }

    @EngineeringElement {
        sourceId = "IF-OPEN-OTM-SCHEMA";
        conceptKind = "interface_definition";
    }
    interface def 'IF-OPEN-OTM-SCHEMA' {
        end port 'source' : EngineeringPort;
        end port 'target' : EngineeringPort;
        attribute 'protocol' : 'String' = "json-schema";
        attribute 'endpoint' : 'String' = "Open Threat Model JSON";
    }

    @EngineeringElement {
        sourceId = "IF-STRUCTURIZR-VALIDATOR-CLI";
        conceptKind = "interface_definition";
    }
    interface def 'IF-STRUCTURIZR-VALIDATOR-CLI' {
        end port 'source' : EngineeringPort;
        end port 'target' : EngineeringPort;
        attribute 'protocol' : 'String' = "cli";
        attribute 'endpoint' : 'String' = "structurizr validate";
    }

    @EngineeringElement {
        sourceId = "IF-SYSML-V2-TOOLCHAIN-CLI";
        conceptKind = "interface_definition";
    }
    interface def 'IF-SYSML-V2-TOOLCHAIN-CLI' {
        end port 'source' : EngineeringPort;
        end port 'target' : EngineeringPort;
        attribute 'protocol' : 'String' = "cli";
        attribute 'endpoint' : 'String' = "the pinned SysML v2 validator and KPAR packaging tools";
    }

    @EngineeringElement {
        sourceId = "IF-THREAT-DRAGON-SCHEMA";
        conceptKind = "interface_definition";
    }
    interface def 'IF-THREAT-DRAGON-SCHEMA' {
        end port 'source' : EngineeringPort;
        end port 'target' : EngineeringPort;
        attribute 'protocol' : 'String' = "json-schema";
        attribute 'endpoint' : 'String' = "Threat Dragon v2 threat model JSON";
    }

    @EngineeringElement {
        sourceId = "IF-TRLC-CLI";
        conceptKind = "interface_definition";
    }
    interface def 'IF-TRLC-CLI' {
        end port 'source' : EngineeringPort;
        end port 'target' : EngineeringPort;
        attribute 'protocol' : 'String' = "cli";
        attribute 'endpoint' : 'String' = "trlc";
    }

    @EngineeringElement {
        sourceId = "MODE-CI-VALIDATION";
        conceptKind = "engineering_extension";
    }
    attribute 'MODE-CI-VALIDATION';

    @EngineeringElement {
        sourceId = "MODE-DRY-RUN";
        conceptKind = "engineering_extension";
    }
    attribute 'MODE-DRY-RUN';

    @EngineeringElement {
        sourceId = "MODE-LOCAL-DEVELOPMENT";
        conceptKind = "engineering_extension";
    }
    attribute 'MODE-LOCAL-DEVELOPMENT';

    @EngineeringElement {
        sourceId = "MODE-RULE-ENFORCE-NEW";
        conceptKind = "engineering_extension";
    }
    attribute 'MODE-RULE-ENFORCE-NEW';

    @EngineeringElement {
        sourceId = "MODE-TIER-AT-LEAST-PRODUCT";
        conceptKind = "engineering_extension";
    }
    attribute 'MODE-TIER-AT-LEAST-PRODUCT';

    @EngineeringElement {
        sourceId = "POAM-CONSISTENCY-BATCH1";
        conceptKind = "engineering_extension";
    }
    attribute 'POAM-CONSISTENCY-BATCH1';

    @EngineeringElement {
        sourceId = "POAM-CONSISTENCY-CONTROLS";
        conceptKind = "engineering_extension";
    }
    attribute 'POAM-CONSISTENCY-CONTROLS';

    @EngineeringElement {
        sourceId = "POAM-CONSISTENCY-MODEL-LINKS";
        conceptKind = "engineering_extension";
    }
    attribute 'POAM-CONSISTENCY-MODEL-LINKS';

    @EngineeringElement {
        sourceId = "POAM-CONSISTENCY-MODEL-ONLY";
        conceptKind = "engineering_extension";
    }
    attribute 'POAM-CONSISTENCY-MODEL-ONLY';

    @EngineeringElement {
        sourceId = "POAM-HUMAN-REVIEW-2026-11-27";
        conceptKind = "engineering_extension";
    }
    attribute 'POAM-HUMAN-REVIEW-2026-11-27';

    @EngineeringElement {
        sourceId = "POAM-HUMAN-REVIEW-2026-12-01";
        conceptKind = "engineering_extension";
    }
    attribute 'POAM-HUMAN-REVIEW-2026-12-01';

    @EngineeringElement {
        sourceId = "POAM-HUMAN-REVIEW-2026-12-03";
        conceptKind = "engineering_extension";
    }
    attribute 'POAM-HUMAN-REVIEW-2026-12-03';

    @EngineeringElement {
        sourceId = "POAM-HUMAN-REVIEW-2026-12-07";
        conceptKind = "engineering_extension";
    }
    attribute 'POAM-HUMAN-REVIEW-2026-12-07';

    @EngineeringElement {
        sourceId = "POAM-HUMAN-REVIEW-2026-12-08";
        conceptKind = "engineering_extension";
    }
    attribute 'POAM-HUMAN-REVIEW-2026-12-08';

    @EngineeringElement {
        sourceId = "POAM-HUMAN-REVIEW-AI-DECIDES-2026-12-11";
        conceptKind = "engineering_extension";
    }
    attribute 'POAM-HUMAN-REVIEW-AI-DECIDES-2026-12-11';

    @EngineeringElement {
        sourceId = "POAM-HUMAN-REVIEW-BOARD-SIMULATORS-2026-12-11";
        conceptKind = "engineering_extension";
    }
    attribute 'POAM-HUMAN-REVIEW-BOARD-SIMULATORS-2026-12-11';

    @EngineeringElement {
        sourceId = "POAM-HUMAN-REVIEW-EA-2026-12-09";
        conceptKind = "engineering_extension";
    }
    attribute 'POAM-HUMAN-REVIEW-EA-2026-12-09';

    @EngineeringElement {
        sourceId = "POAM-HUMAN-REVIEW-EA-FIELDS-2026-12-10";
        conceptKind = "engineering_extension";
    }
    attribute 'POAM-HUMAN-REVIEW-EA-FIELDS-2026-12-10';

    @EngineeringElement {
        sourceId = "POAM-HUMAN-REVIEW-ELECTRONICS-2026-12-11";
        conceptKind = "engineering_extension";
    }
    attribute 'POAM-HUMAN-REVIEW-ELECTRONICS-2026-12-11';

    @EngineeringElement {
        sourceId = "POAM-HUMAN-REVIEW-ELECTRONICS-DESIGN-2026-12-11";
        conceptKind = "engineering_extension";
    }
    attribute 'POAM-HUMAN-REVIEW-ELECTRONICS-DESIGN-2026-12-11';

    @EngineeringElement {
        sourceId = "POAM-HUMAN-REVIEW-STRATEGY-2026-12-08";
        conceptKind = "engineering_extension";
    }
    attribute 'POAM-HUMAN-REVIEW-STRATEGY-2026-12-08';

    @EngineeringElement {
        sourceId = "POAM-HUMAN-REVIEW-STRATEGY-API-2026-12-09";
        conceptKind = "engineering_extension";
    }
    attribute 'POAM-HUMAN-REVIEW-STRATEGY-API-2026-12-09';

    @EngineeringElement {
        sourceId = "POAM-MCP-PATH-FUZZING";
        conceptKind = "engineering_extension";
    }
    attribute 'POAM-MCP-PATH-FUZZING';

    @EngineeringElement {
        sourceId = "POAM-REGISTRY-DEFAULT-2026-12-15";
        conceptKind = "engineering_extension";
    }
    attribute 'POAM-REGISTRY-DEFAULT-2026-12-15';

    @EngineeringElement {
        sourceId = "POAM-TIER-OPERATIONAL-01";
        conceptKind = "engineering_extension";
    }
    attribute 'POAM-TIER-OPERATIONAL-01';

    @EngineeringElement {
        sourceId = "POAM-TIER-OPERATIONAL-02";
        conceptKind = "engineering_extension";
    }
    attribute 'POAM-TIER-OPERATIONAL-02';

    @EngineeringElement {
        sourceId = "POAM-TIER-OPERATIONAL-03";
        conceptKind = "engineering_extension";
    }
    attribute 'POAM-TIER-OPERATIONAL-03';

    @EngineeringElement {
        sourceId = "POAM-TIER-OPERATIONAL-04";
        conceptKind = "engineering_extension";
    }
    attribute 'POAM-TIER-OPERATIONAL-04';

    @EngineeringElement {
        sourceId = "POAM-TIER-OPERATIONAL-05";
        conceptKind = "engineering_extension";
    }
    attribute 'POAM-TIER-OPERATIONAL-05';

    @EngineeringElement {
        sourceId = "POAM-TIER-OPERATIONAL-06";
        conceptKind = "engineering_extension";
    }
    attribute 'POAM-TIER-OPERATIONAL-06';

    @EngineeringElement {
        sourceId = "POAM-TIER-OPERATIONAL-07";
        conceptKind = "engineering_extension";
    }
    attribute 'POAM-TIER-OPERATIONAL-07';

    @EngineeringElement {
        sourceId = "POAM-TIER-OPERATIONAL-08";
        conceptKind = "engineering_extension";
    }
    attribute 'POAM-TIER-OPERATIONAL-08';

    @EngineeringElement {
        sourceId = "POAM-TIER-OPERATIONAL-09";
        conceptKind = "engineering_extension";
    }
    attribute 'POAM-TIER-OPERATIONAL-09';

    @EngineeringElement {
        sourceId = "POAM-TIER-OPERATIONAL-10";
        conceptKind = "engineering_extension";
    }
    attribute 'POAM-TIER-OPERATIONAL-10';

    @EngineeringElement {
        sourceId = "POAM-TIER-OPERATIONAL-11";
        conceptKind = "engineering_extension";
    }
    attribute 'POAM-TIER-OPERATIONAL-11';

    @EngineeringElement {
        sourceId = "POAM-TIER-OPERATIONAL-12";
        conceptKind = "engineering_extension";
    }
    attribute 'POAM-TIER-OPERATIONAL-12';

    @EngineeringElement {
        sourceId = "POAM-TIER-OPERATIONAL-13";
        conceptKind = "engineering_extension";
    }
    attribute 'POAM-TIER-OPERATIONAL-13';

    @EngineeringElement {
        sourceId = "POAM-TIER-OPERATIONAL-14";
        conceptKind = "engineering_extension";
    }
    attribute 'POAM-TIER-OPERATIONAL-14';

    @EngineeringElement {
        sourceId = "POAM-TIER-OPERATIONAL-15";
        conceptKind = "engineering_extension";
    }
    attribute 'POAM-TIER-OPERATIONAL-15';

    @EngineeringElement {
        sourceId = "POAM-TIER-OPERATIONAL-16";
        conceptKind = "engineering_extension";
    }
    attribute 'POAM-TIER-OPERATIONAL-16';

    @EngineeringElement {
        sourceId = "POAM-TRACE-COVERAGE-GATE";
        conceptKind = "engineering_extension";
    }
    attribute 'POAM-TRACE-COVERAGE-GATE';

    @EngineeringElement {
        sourceId = "REF-CUE-OCI-MODULE-REGISTRY";
        conceptKind = "engineering_extension";
    }
    attribute 'REF-CUE-OCI-MODULE-REGISTRY';

    @EngineeringElement {
        sourceId = "REF-ENGFLOW-CHECK-WRAPPER";
        conceptKind = "engineering_extension";
    }
    attribute 'REF-ENGFLOW-CHECK-WRAPPER';

    @EngineeringElement {
        sourceId = "REF-GO-TOOLCHAIN";
        conceptKind = "engineering_extension";
    }
    attribute 'REF-GO-TOOLCHAIN';

    @EngineeringElement {
        sourceId = "REF-LOBSTER-TOOLCHAIN";
        conceptKind = "engineering_extension";
    }
    attribute 'REF-LOBSTER-TOOLCHAIN';

    @EngineeringElement {
        sourceId = "REF-NAF-V4-1-SPECIFICATION";
        conceptKind = "engineering_extension";
    }
    attribute 'REF-NAF-V4-1-SPECIFICATION';

    @EngineeringElement {
        sourceId = "REF-OPEN-OTM-SCHEMA";
        conceptKind = "engineering_extension";
    }
    attribute 'REF-OPEN-OTM-SCHEMA';

    @EngineeringElement {
        sourceId = "REF-STRUCTURIZR-VALIDATOR";
        conceptKind = "engineering_extension";
    }
    attribute 'REF-STRUCTURIZR-VALIDATOR';

    @EngineeringElement {
        sourceId = "REF-SYSML-V2-TOOLCHAIN";
        conceptKind = "engineering_extension";
    }
    attribute 'REF-SYSML-V2-TOOLCHAIN';

    @EngineeringElement {
        sourceId = "REF-THREAT-DRAGON-SCHEMAS";
        conceptKind = "engineering_extension";
    }
    attribute 'REF-THREAT-DRAGON-SCHEMAS';

    @EngineeringElement {
        sourceId = "REF-TRLC-TOOLCHAIN";
        conceptKind = "engineering_extension";
    }
    attribute 'REF-TRLC-TOOLCHAIN';

    @EngineeringElement {
        sourceId = "REQ-EMG-001";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-001' {
        attribute 'text' : 'String' = "While local development mode is active, when model updated event is received, the engineering model go shall validate architecture model before generation run is requested.";
        attribute 'notes' : 'String' = "Validation must gate all generation flows.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-003";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-003' {
        attribute 'text' : 'String' = "While model is valid, when generation run is requested, the engineering model go shall produce AsciiDoc architecture publication output without whitespace-only lines.";
        attribute 'notes' : 'String' = "Human-readable architecture output remains required and shall be clean for version control and downstream processing. engdoc and the other generators that take an output file (engtrace, engnaf, engoscal, engsysml, engstruct, engdragon, englobster) create the directories above it (cliflags.WriteOutputFile), so --out generated/ARCHITECTURE.adoc works in a fresh checkout.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-004";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-004' {
        attribute 'text' : 'String' = "Where threat export is enabled, when generation run is requested, the engineering model go shall export threat dragon json artifact plus open threat model artifact.";
        attribute 'notes' : 'String' = "Threat model interchange output contract.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-005";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-005' {
        attribute 'text' : 'String' = "Where structurizr export is enabled, when generation run is requested, the engineering model go shall export structurizr dsl artifact.";
        attribute 'notes' : 'String' = "Structurizr DSL is exported for C4 visualization; the exported DSL is validated best-effort by the validate-all gauntlet when a Structurizr validator is available.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-006";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-006' {
        attribute 'text' : 'String' = "Where traceability export is enabled, when generation run is requested, the engineering model go shall produce trlc package plus lobster trace report artifacts.";
        attribute 'notes' : 'String' = "Traceability outputs required for assurance workflows.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-007";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-007' {
        attribute 'text' : 'String' = "While mcp server is enabled, when mcp tool call is received and catalog references resolve successfully, the engineering model go shall return mcp tool result with schema version and structured error fields.";
        attribute 'notes' : 'String' = "MCP response contract stability requirement. engmcp reads newline-delimited JSON-RPC (the MCP stdio transport) and Content-Length framed messages and answers each in its own framing, with the same 8 MiB limit; an initialize request without initializationOptions.modelPath loads engmod.yml of the working directory when it is a regular file (Server.SetDefaultModelPath), and an explicit modelPath wins.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-008";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-008' {
        attribute 'text' : 'String' = "If path argument is outside repository workspace boundary, then the engineering model go shall reject the path argument with a structured error.";
        attribute 'notes' : 'String' = "Filesystem trust boundary guardrail.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-009";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-009' {
        attribute 'text' : 'String' = "While ci validation mode is active, when generation run is requested, the engineering model go shall execute validation plus tests before artifact generated event is raised.";
        attribute 'notes' : 'String' = "CI installs only the runtimes required by validation, uses mutually compatible exact validator versions and supported command-line semantics for those versions, and configures dependency caches only when their native project metadata exists, so setup and validation do not fail before the validation gauntlet completes.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-010";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-010' {
        attribute 'text' : 'String' = "Where requirement trace is complete, when model check is requested, the engineering model go shall infer traceability coverage from trace markers.";
        attribute 'notes' : 'String' = "Links runtime, code, and test markers to modeled requirement coverage. Python and JavaScript declarations, C and C++ definitions (tree-sitter, without running the preprocessor) and lexical Verilog modules support explicit source links. Python decorators preserve definition coordinates; strings cannot create trace or ownership markers, and syntax errors are diagnosed; Verilog extraction does not elaborate HDL or expand macros. Individual source files and overlapping source directories preserve distinct file identities without double counting. Code and metadata scanning excludes dependency caches (node_modules, vendor) and dot-directories (.git, .engmod, tool caches) so coverage reflects only committed first-party source and stays reproducible.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-011";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-011' {
        attribute 'text' : 'String' = "Where external schema dependencies are available, if schema checks mismatch expected constraints, then the engineering model go shall fail validation.";
        attribute 'notes' : 'String' = "Protect export integrity when schema trust fails.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-012";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-012' {
        attribute 'text' : 'String' = "The engineering model go shall generate artifacts deterministically so that regeneration is reproducible.";
        attribute 'notes' : 'String' = "Generation uses stable ordering and controlled metadata so maintained artifacts are bit-for-bit reproducible. The validation gauntlet regenerates every maintained example and applies authoritative parsers or schemas where available plus semantic and idiomatic checks for each published format.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-013";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-013' {
        attribute 'text' : 'String' = "Where traceability export is enabled, when generation run is requested, the engineering model go shall export an OSCAL aggregate profile plus SSP plus assessment plan plus assessment results plus POA&M artifacts when the corresponding compliance plus remediation content is applicable.";
        attribute 'notes' : 'String' = "OSCAL documents use version 1.1.2 structures, deterministic metadata, resolvable sibling import links, aggregate every implemented compliance framework, and omit inapplicable documents rather than emitting schema-invalid empty artifacts.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-014";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-014' {
        attribute 'text' : 'String' = "Where architecture decision records are authored, when generation run is requested, the engineering model go shall publish architecture decision records document linked from AsciiDoc architecture publication output.";
        attribute 'notes' : 'String' = "ADRs are first-class model content but are published separately from the main architecture narrative.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-015";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-015' {
        attribute 'text' : 'String' = "Where gemara export is enabled, when generation run is requested, the engineering model go shall render OpenSSF Gemara model artifacts.";
        attribute 'notes' : 'String' = "Gemara is a first-class GRC rendering of the model, validated against the published Gemara schemas via the go-gemara SDK.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-016";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-016' {
        attribute 'text' : 'String' = "Where system composition is enabled, when generation run is requested, the engineering model go shall resolve the subsystem references declared by the parent system from local subdirectory paths.";
        attribute 'notes' : 'String' = "Recursive system-of-systems composition; local subdirectory references and manifest dependencies; the clone of external git repositories into the .engmod cache (ADR-EMG-008) was retired with REQ-EMG-027.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-017";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-017' {
        attribute 'text' : 'String' = "Where system composition is enabled, if subsystem reference resolves outside repository workspace boundary, then the engineering model go shall reject the subsystem reference.";
        attribute 'notes' : 'String' = "Downward-only references remain within the workspace; mirrors the MCP path-boundary guardrail.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-018";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-018' {
        attribute 'text' : 'String' = "Where system composition is enabled, if subsystem reference graph contains a cycle, then the engineering model go shall reject the subsystem reference graph.";
        attribute 'notes' : 'String' = "Subsystem references must form a directed acyclic graph (ADR-EMG-009).";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-019";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-019' {
        attribute 'text' : 'String' = "Where system composition is enabled, when generation run is requested, the engineering model go shall resolve cross-system references using subsystem-qualified identifiers.";
        attribute 'notes' : 'String' = "Identifiers are scoped per system; cross-system references are qualified by subsystem to avoid collisions.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-020";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-020' {
        attribute 'text' : 'String' = "Where system composition is enabled, when generation run is requested, the engineering model go shall materialize parent-to-subsystem allocation traceability in the composed output without modifying any subsystem model.";
        attribute 'notes' : 'String' = "Retired by ADR-EMG-078: composition.allocations and the materialized allocations are removed; a requirement link (reqLinks) is the only trace between models.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-021";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-021' {
        attribute 'text' : 'String' = "Where system composition is enabled, when generation run is requested, the engineering model go shall report each subsystem required interface that the parent system does not satisfy.";
        attribute 'notes' : 'String' = "Subsystems publish a provides-and-requires contract; the parent must satisfy each required interface.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-022";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-022' {
        attribute 'text' : 'String' = "Where system composition is enabled, when generation run is requested, the engineering model go shall reject an allocation that targets a subsystem identifier not published in the subsystem contract.";
        attribute 'notes' : 'String' = "Retired by ADR-EMG-078: composition.allocations is removed, so there is no allocation to reject; a model that carries it fails the load with field not allowed (REQ-EMG-187, REQ-EMG-218).";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-023";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-023' {
        attribute 'text' : 'String' = "When generation run is requested, the engineering model go shall flag any requirement that links to another requirement in the same document.";
        attribute 'notes' : 'String' = "Requirements carry no tiers. A requirement is either delegated to a subsystem through a downward composition allocation or implemented here, and the delegation link alone tells the two apart. Linking requirements to one another inside a document recreates tier coupling and is confusing across system boundaries, so it is flagged.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-024";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-024' {
        attribute 'text' : 'String' = "Where hardware interfaces are authored, when generation run is requested, the engineering model go shall render the hardware to software interface allocation view.";
        attribute 'notes' : 'String' = "Hardware items and hardware interfaces capture the HW/SW interface (ICD/IRS) for the interface-control view.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-025";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-025' {
        attribute 'text' : 'String' = "Where system composition is enabled, when generation run is requested, the engineering model go shall produce a system requirement allocation matrix aggregated across the composed subsystems.";
        attribute 'notes' : 'String' = "Retired by ADR-EMG-078: the system requirement allocation matrix came from composition.allocations, which is removed; requirement links trace across models.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-026";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-026' {
        attribute 'text' : 'String' = "Where system composition is enabled, when generation run is requested, the engineering model go shall render in the requirement view the delegation link from each delegated requirement to the specific subsystem requirement that satisfies it.";
        attribute 'notes' : 'String' = "A provided contract entry names (ref) the subsystem requirement that realizes it, so a parent delegation traces to exactly the requirement that satisfies it. An allocated capability with no such ref is flagged as untraceable, and a ref to a requirement the subsystem does not define is rejected.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-027";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-027' {
        attribute 'text' : 'String' = "Where system composition is enabled, when generation run is requested, the engineering model go shall resolve an external git subsystem reference by cloning the repository into the workspace .engmod cache.";
        attribute 'notes' : 'String' = "Retired: the engine no longer clones external git repositories. A schema version 2 subsystem resolves through a manifest dependency (local path, workspace replacement or exact CUE module version, REQ-EMG-047, REQ-EMG-048), and composition.clone_failed no longer exists. Former behavior: a subsystem may reference an external repository with git (and an optional rev and path). The model is cloned once into .engmod/subsystems/<id> — a gitignored, temporary cache reused while it points at the same repository — and resolved like a local subsystem, giving a full cross-repository composed view. References stay downward-only.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-028";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-028' {
        attribute 'text' : 'String' = "If code trace link names no model target, then the engineering model go shall reject the code trace link.";
        attribute 'notes' : 'String' = "Code markers (TRLC-LINKS to a requirement, ENGMODEL-LINKS to a model element) are existence-checked against the model, not only shape-checked, so a link to a deleted or mistyped id is a dangling link and fails the build. A trace link is only checked for the model that owns its code (see REQ-EMG-030 scoping).";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-029";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-029' {
        attribute 'text' : 'String' = "When generation run is requested, the engineering model go shall flag each requirement that is traced by neither code nor verification nor a downward delegation.";
        attribute 'notes' : 'String' = "An orphan requirement has no implementing code symbol, no verification, and is not delegated to a subsystem; it is a coverage gap surfaced as a warning so it is visible without breaking the build.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-030";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-030' {
        attribute 'text' : 'String' = "When generation run is requested, the engineering model go shall export a machine-readable traceability matrix that links each requirement to its implementing code plus verification plus delegated subsystem requirement.";
        attribute 'notes' : 'String' = "One consolidated matrix (JSON) replaces having to read it out of prose and diagrams. Test-only source links count as verification, not production implementation. Code is attributed to the model whose engmod.yml is its nearest enclosing root, so a parent model never validates or counts a child model's trace links (monorepo scoping).";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-031";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-031' {
        attribute 'text' : 'String' = "When requirements delta is received, the engineering model go shall strictly validate requirements delta schema plus stable identifier operation uniqueness.";
        attribute 'notes' : 'String' = "Version 1 supports add, whole-entity update, and remove operations. Unknown fields, empty operations, duplicate operations, adds of existing IDs, and updates or removals of missing IDs are rejected.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-032";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-032' {
        attribute 'text' : 'String' = "While dry run mode is active, when requirements delta is received, the engineering model go shall validate candidate architecture model without modifying requirements document.";
        attribute 'notes' : 'String' = "The candidate reuses complete-model structural, catalog, EARS, and internal-link validation before any write is permitted.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-033";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-033' {
        attribute 'text' : 'String' = "While model is valid, when requirements delta apply is requested, the engineering model go shall atomically replace requirements document.";
        attribute 'notes' : 'String' = "The YAML AST merger preserves unchanged nodes and comments. Atomic replacement preserves file permissions and refuses a candidate with blocking diagnostics.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-034";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-034' {
        attribute 'text' : 'String' = "When requirements delta is received, the engineering model go shall produce deterministic requirements change summary.";
        attribute 'notes' : 'String' = "The summary sorts added, updated, and removed stable IDs and reports changed fields for whole-entity updates.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-035";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-035' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall normalize architecture model plus requirements document into canonical semantic model.";
        attribute 'notes' : 'String' = "The canonical semantic model is SysML v2 and KerML aligned. Existing Engineering Model concepts map into that model once; the authored YAML is the single input and no legacy adapter exists (ADR-EMG-061); it must not create a parallel set of parts, interfaces, flows, requirements, allocations, or views.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-036";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-036' {
        attribute 'text' : 'String' = "Where sysml export is enabled, when generation run is requested, the engineering model go shall generate sysml v2 model artifact from canonical semantic model.";
        attribute 'notes' : 'String' = "The exporter preserves stable identifiers and maps standard concepts to native SysML v2 or KerML semantics. Engineering-specific concepts may use explicit typed SysML metadata definitions, but canonical data without a native target representation must be omitted rather than encoded in descriptions, opaque payloads, generic property bags, or sidecar files.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-037";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-037' {
        attribute 'text' : 'String' = "While ci validation mode is active, when generation run is requested, the engineering model go shall validate sysml v2 model artifact before artifact generated event is raised.";
        attribute 'notes' : 'String' = "Validation must report unsupported or lossy mappings and progress toward abstract-syntax, textual-syntax, semantic, and model-interchange conformance. A syntactically valid subset export must not be described as a complete SysML v2 semantic superset.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-038";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-038' {
        attribute 'text' : 'String' = "Where sysml export is enabled, when generation run is requested, the engineering model go shall validate canonical semantic model against sysml v2 metamodel.";
        attribute 'notes' : 'String' = "The pinned formal SysML 2.0 and KerML 1.0 metamodel is the source of truth for supported classes, properties, relationships, ownership, and multiplicities. Generated CUE constraints and semantic registries must not be maintained as independent handwritten copies.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-039";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-039' {
        attribute 'text' : 'String' = "While ci validation mode is active, if sysml v2 metamodel coverage is incomplete, then the engineering model go shall fail validation.";
        attribute 'notes' : 'String' = "Coverage is complete only when every normative metaclass and property in the pinned formal release is represented, explicitly excluded as derived, or implemented as a typed Engineering Model extension with executable evidence.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-040";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-040' {
        attribute 'text' : 'String' = "When generation run is requested, the engineering model go shall preserve the deterministic native sysml v2 source through project interchange round trip.";
        attribute 'notes' : 'String' = "Sysand owns normative KPAR packaging and reopening. Verification compares the reopened SysML source byte-for-byte with a fresh projection and validates both sources with the pinned official parser; it does not claim lossless reconstruction of canonical concepts omitted from SysML.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-041";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-041' {
        attribute 'text' : 'String' = "Where naf profile authoring is enabled, when model check is requested, the engineering model go shall validate naf v4.1 stakeholder plus concern plus viewpoint metadata against canonical model references.";
        attribute 'notes' : 'String' = "NAF-specific YAML contains profile metadata only. Capability, service, logical, resource, behavior, interface, and requirement concepts remain represented once in the canonical SysML and KerML aligned semantic graph.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-042";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-042' {
        attribute 'text' : 'String' = "Where naf export is enabled, when generation run is requested, the engineering model go shall generate deterministic naf v4.1 architecture document from referenced canonical model views.";
        attribute 'notes' : 'String' = "Each NAF architecture product uses an official NAF v4.1 viewpoint code and references an existing Engmod view so generated content preserves canonical identities and relationships.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-043";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-043' {
        attribute 'text' : 'String' = "While ci validation mode is active, when generation run is requested, the engineering model go shall reject unsupported naf version plus unknown viewpoint code plus dangling profile reference before artifact generated event is raised.";
        attribute 'notes' : 'String' = "Validation covers stakeholder actor bindings, concern ownership, architecture-product concern references, and Engmod view references.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-044";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-044' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall load schema version 2 engmod manifest plus catalog plus requirements plus architecture plus behavior plus assurance plus compliance plus views plus decisions documents into one canonical semantic model.";
        attribute 'notes' : 'String' = "engmod.yml is the only model entry point and the files of every document are explicit (a list of paths or globs, REQ-EMG-212). YAML is the authoring format and CUE is the schema authority. Requirements may carry format-neutral qualification metadata such as title, category, rationale, source references, verification methods and criteria, priority, criticality, status, derived disposition, and tags. Views own design narratives plus generic document definitions, document-control metadata, content selections, authored sections, and external references; architecture does not contain behavior, assurance, compliance, dependency source, NAF, or projection-specific declarations.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-045";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-045' {
        attribute 'text' : 'String' = "While mcp server is enabled, when mcp tool call is received and catalog references resolve successfully, the engineering model go shall return schema version 2 model authoring contract.";
        attribute 'notes' : 'String' = "The contract contains the manifest document map, authoritative CUE schema for each domain document, stable-ID and typed-relationship conventions, dependency publication aliases, valid references, and recommended task-scoped authoring order.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-046";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-046' {
        attribute 'text' : 'String' = "While ci validation mode is active, when generation run is requested, the engineering model go shall reject model input that violates the schema version 2 manifest or any referenced domain document contract before artifact generated event is raised.";
        attribute 'notes' : 'String' = "Missing documents, unsupported versions, unknown fields, duplicate concepts, invalid document-control values, incomplete derived requirement rationale, unresolved document content selections, unresolved local or qualified references, dependency publication violations, and cross-domain ownership violations are blocking. A CUE schema error inside a list item with an id is summarized first with the file and line, the item path and id and the field (required field edition is missing, field colour is not allowed, one line for a value no branch of an enumeration allows); the load stays strict, since a document that does not decode has no runtime representation to report findings on.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-047";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-047' {
        attribute 'text' : 'String' = "Where system composition is enabled, when generation run is requested, the engineering model go shall resolve each exact CUE module version from the OCI registry configured by CUE_REGISTRY.";
        attribute 'notes' : 'String' = "Dependencies are declared only in engmod.yml with an alias, major-qualified module path, exact semantic version, and selected publications. The resolved module contains engmod.yml, its domain documents, and cue.mod/module.cue. An unset or blank CUE_REGISTRY resolves as none, and a CUE_REGISTRY of prefix routes only gets none as its default registry, so the engine does not fall back to CUE's public default registry (registry.cue.works) for a module no route names; a file: or inline: CUE_REGISTRY configuration is used as written, and CUE gives one without a defaultRegistry its public registry as the default, so it names its defaultRegistry itself (none for no registry). The engws publication check resolves with the same default (REQ-EMG-068). A model check composes too: engws check runs GenerateAsciiDoc and GenerateCompositionFromFile (internal/engws/check.go), so the requirement also applies to EVT-MODEL-CHECK-REQUESTED.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-048";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-048' {
        attribute 'text' : 'String' = "Where a model workspace replacement is declared, when generation run is requested, the engineering model go shall resolve the matching manifest dependency from the replacement repository without changing module identity or selected publications.";
        attribute 'notes' : 'String' = "engmod.work.yml maps module paths to local repositories for offline multi-repository development. A generated engmod.lock.yml records exact module versions and OCI digests but is not an authored semantic document.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-049";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-049' {
        attribute 'text' : 'String' = "While ci validation mode is active, when generation run is requested, the engineering model go shall reject invalid manifest dependency plus publication plus workspace replacement plus qualified reference declarations.";
        attribute 'notes' : 'String' = "Every dependency requires one alias, one major-qualified module path, one exact version, and at least one exported publication. Aliases are unique, module identities match cue.mod/module.cue, workspace paths remain contained, imported references use alias double-colon stable-id syntax, and transitive entities are unavailable unless re-exported. A resolved dependency (registry module or workspace replacement) is confined to its module root: before any of its documents is read, every document reference, inferenceHints runtimeSources entry and inferenceHints exclude glob, engmod.yml and cue.mod/module.cue that is absolute or resolves after symlinks outside the module is rejected as composition.dependency_path_escape naming the dependency alias and field, and no content of the target is read; the root model's own paths are not confined this way. A fetched module zip is checked before extraction (modzip rejects .. and absolute entries, the registry client verifies the blob digest) and an entry that is not a regular file or directory, such as a symlink, fails the fetch.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-050";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-050' {
        attribute 'text' : 'String' = "When example validation is requested, the engineering model go shall validate a schema version 2 company portfolio composed from multiple product systems that reuse published hardware plus software plus security plus compliance facets across repository boundaries.";
        attribute 'notes' : 'String' = "The reference workspace demonstrates explicit domain documents, dependency publication selection, qualified imported references, requirement delegation, contract satisfaction, inherited company controls, technical security controls, employee lifecycle compliance, provenance, exact OCI coordinates, local workspace replacements, and complete native format projections.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-051";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-051' {
        attribute 'text' : 'String' = "Where system composition is enabled, when generation run is requested, the engineering model go shall import only explicitly selected dependency publications with qualified identity plus source provenance.";
        attribute 'notes' : 'String' = "Each dependency publication exposes typed architecture, behavior, assurance, compliance, requirement, and view references. Imported entities retain module path, exact version, digest, source model, and publication identity; unexported dependency entities remain inaccessible.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-052";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-052' {
        attribute 'text' : 'String' = "Where six-view example output is enabled, when generation run is requested, the engineering model go shall generate deterministic use-case plus logical plus process plus physical plus implementation plus deployment view artifacts plus native SysML from one schema version 2 YAML bundle.";
        attribute 'notes' : 'String' = "The acceptance example preserves viewpoint separation, hierarchical capabilities, ordered typed interactions, nested hardware and software structures, ports, connections, engineering values, and software-to-hardware allocations. Mermaid sources and SVG renderings are generated without depending on authored SysML source files.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-053";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-053' {
        attribute 'text' : 'String' = "Where do-178c dal c readiness output is enabled, when model check is requested, the engineering model go shall load a strict aviation assurance profile plus lifecycle data plus verification evidence plus configuration baselines plus tool assessments plus structural coverage summaries.";
        attribute 'notes' : 'String' = "The model references DO-178C or ED-12C and customer-controlled licensed objective identifiers without reproducing normative objective text. It distinguishes declared, planned, executed, reviewed, accepted, not-applicable, and authority-accepted evidence states.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-054";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-054' {
        attribute 'text' : 'String' = "Where do-178c dal c readiness output is enabled, when generation run is requested, the engineering model go shall reject incomplete or inconsistent requirement classification plus derived requirement disposition plus verification chain plus independence plus baseline plus structural coverage plus tool assessment evidence.";
        attribute 'notes' : 'String' = "DAL assignment and objective applicability remain externally authorized inputs. Statement coverage is imported evidence tied to an exact build and environment; the tool does not perform safety assessment, coverage measurement, reviewer qualification, tool qualification, or certification approval.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-055";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-055' {
        attribute 'text' : 'String' = "Where do-178c dal c readiness output is enabled, when generation run is requested, the engineering model go shall generate deterministic draft lifecycle data index plus objective evidence matrix plus requirements trace matrix plus verification summary plus structural coverage summary plus tool assessment register plus configuration index plus open gap report plus software accomplishment summary.";
        attribute 'notes' : 'String' = "Every output is visibly marked as draft evidence-readiness material, identifies its source baseline and unresolved gaps, and states that responsible human review plus configuration control plus certification authority acceptance remain required.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-056";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-056' {
        attribute 'text' : 'String' = "When example validation is requested, the engineering model go shall validate a schema version 2 DAL C flight control software example with placeholder planning plus requirements plus design plus code plus verification plus coverage plus configuration plus quality assurance plus certification liaison evidence.";
        attribute 'notes' : 'String' = "The example demonstrates realistic output shapes and intentionally open findings without claiming DO-178C compliance or certification.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-057";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-057' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall derive the default code scan root from the enclosing module boundary.";
        attribute 'notes' : 'String' = "Without codeSources or an explicit code root, the scan root is the git working tree root, unless another engmod.yml exists between the manifest directory and that root, in which case it is the manifest directory. Directories holding another engmod.yml belong to that module and are skipped. Files ignored by git and paths matching inferenceHints.exclude glob patterns (relative to the module root, with dir/** for whole subtrees) are skipped. Explicit codeSources and code roots still override the default root.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-058";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-058' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall assign path-derived CODE identifiers to every in-scope file with its declarations.";
        attribute 'notes' : 'String' = "A file identifier is CODE- followed by its module-root-relative path, upper-cased with runs of non-alphanumeric characters folded to one hyphen (app/internal/capture.go becomes CODE-APP-INTERNAL-CAPTURE-GO). A declaration identifier appends two hyphens and the folded declaration name, so same-named declarations in different files stay distinct. Explicit TRACE-ID markers keep their authored value. Identifiers do not carry commit or blob versions because the model and the code are versioned together.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-059";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-059' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall resolve authored references to CODE identifiers against the in-scope module files.";
        attribute 'notes' : 'String' = "An unknown CODE identifier is a broken reference, an identifier produced by more than one file or declaration is rejected as ambiguous, and inferred RT- and AUTO- identifiers remain unreferenceable. The code index is built only when the model references a CODE identifier, so models without such references pay no scanning cost.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-060";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-060' {
        attribute 'text' : 'String' = "If referenced element uri addresses a local path, then the engineering model go shall reject the referenced element.";
        attribute 'notes' : 'String' = "Referenced elements describe artifacts outside the repository. A uri without a scheme or with the file scheme is rejected with a hint to reference the CODE identifier instead. A referenced element with a uri must declare a version unless the uri itself is immutable (a doi, or a uri carrying a full 40-hex commit id). Referenced elements without a uri remain valid for offline documents identified by number and edition.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-061";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-061' {
        attribute 'text' : 'String' = "The engineering model go shall count a requirement as tested only through test entry points.";
        attribute 'notes' : 'String' = "Test entry points are Go Test/Benchmark/Fuzz/Example functions, Rust";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-062";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-062' {
        attribute 'text' : 'String' = "Where gemara export is enabled, when generation run is requested, the engineering model go shall derive each gemara enforcement disposition plus policy risk treatment from the model status.";
        attribute 'notes' : 'String' = "Only a completed POA&M item is Enforced and only an accepted one Tolerated; planned, in-progress, deferred and unset items are Undetermined, and so is the log aggregate while any item is unresolved. The policy lists a risk as mitigated only when its status is closed and as accepted only when its status is accepted or its response is accept; open and mitigating risks are left out with a gemara.policy_risks_untreated warning. The generator author is typed Software unless overridden. gemara.validate reports claims the model does not support as modelConsistencyErrors.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-063";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-063' {
        attribute 'text' : 'String' = "Where system composition is enabled, when generation run is requested, the engineering model go shall select the model workspace from the ENGMOD_WORK setting.";
        attribute 'notes' : 'String' = "ENGMOD_WORK=off ignores every engmod.work.yml (CI and the pre-push gate); ENGMOD_WORK=<path> uses that file only and skips the parent search; unset searches parent directories as before. A path that does not exist is an error. CLI tools and the MCP server accept --workspace=off|<path> with the same meaning.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-064";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-064' {
        attribute 'text' : 'String' = "Where system composition is enabled, when generation run is requested, the engineering model go shall write or check the composition lock according to the lock mode.";
        attribute 'notes' : 'String' = "While workspace replacements are active the committed engmod.lock.yml is never modified and the resolved lock goes to engmod.lock.local.yml. With ENGMOD_LOCK=check (or --lock=check) the resolved lock is compared with engmod.lock.yml and composition.lock_missing, composition.lock_invalid or composition.lock_mismatch (missing, extra or version-changed dependency, changed content digest after a moved tag) is reported and nothing is written. Exception: while workspace replacements are active the committed lock is not compared (it pins published content, the replacements are local) and the warning composition.lock_check_skipped says that it is checked only with ENGMOD_WORK=off. Otherwise engmod.lock.yml is written as before. A cached registry module is reused offline, except that ENGMOD_MODULE_CACHE=refresh and lock regeneration (write mode with the workspace off) re-fetch every dependency, ENGMOD_MODULE_CACHE=reuse (ResolutionOptions.ModuleCache) reuses the cache offline in every lock mode, and otherwise lock check mode compares each cached module's recorded manifest digest with the registry (one lookup per dependency, cache reused when offline) and re-fetches a moved tag, so a warm cache never masks it while CUE_REGISTRY names a registry. With CUE_REGISTRY unset or blank (none, REQ-EMG-047), lock check mode reuses the cache without the digest comparison, and refresh mode and lock regeneration fail with composition.module_fetch_failed. Diagnostics located in a fetched dependency name it as module@version:path instead of the cache directory.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-065";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-065' {
        attribute 'text' : 'String' = "Where system composition is enabled, when generation run is requested, the engineering model go shall validate each qualified reference against the published entities of the selected dependencies.";
        attribute 'notes' : 'String' = "Covers relationships, flows and flow steps, appliesTo, interface and data references, ownership (functional unit group, interface owner, trust boundary parent, risk, threat and verification owners), view roots and code ENGMODEL-LINKS. Requirements stay local, so trace counts do not include imported requirements. A qualified reference to an entity the dependency does not publish is reported once as composition.unpublished_reference with its field path, not as a generic broken reference. Only reference-typed fields are checked; prose (descriptions, notes, rationale, flow step actions) and file or URL fields (schemaRef, catalogRef, href) may contain :: freely.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-066";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-066' {
        attribute 'text' : 'String' = "Where system composition is enabled, when generation run is requested, the engineering model go shall return the composition diagnostics with the generation result.";
        attribute 'notes' : 'String' = "GenerateAsciiDoc and the trace matrix return every composition diagnostic, so callers need not compose again; composition runs once per call and its result is reused. An unsatisfied required interface is an error for a model of kind system that has no parent and a warning otherwise; an allocation whose target is not a contract provides entry is a warning.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-067";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-067' {
        attribute 'text' : 'String' = "Where system composition is enabled, when generation run is requested, the engineering model go shall show the trace status of each delegated requirement in its target repository.";
        attribute 'notes' : 'String' = "For a delegated row the matrix computes the target requirement's own trace status (implemented, test linked, orphan) from the resolved dependency at its pinned or replaced version and reports it as delegatedStatus. The dependency's code scope is its own module directory (the workspace checkout or the module cache entry) minus its inferenceHints exclude globs, never the consumer repository around it; a dependency without code there shows not-available.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-068";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-068' {
        attribute 'text' : 'String' = "When workspace sync is requested, the engineering model go shall write a local workspace that replaces only changed or pinned checkouts.";
        attribute 'notes' : 'String' = "engws scans direct child directories with engmod.yml. A checkout is changed when its git tree is dirty, HEAD is not at tag v<module.version>, or that version is not in the registry configured by CUE_REGISTRY; .engws.yml pins force local. The root search stops below $HOME (never $HOME or an ancestor) and refuses a world-writable root unless --root names it; every command prints the root first. sync skips with a warning a checkout whose module.path is not a valid major-qualified CUE module path or whose directory name is outside [A-Za-z0-9._-]. sync writes engmod.work.yml with the local checkouts and a go.work with every checkout that has go.mod (a non-local checkout is at its published tag, so go test and go run work in every checkout; go.work is removed when none has go.mod), and writes nothing inside any checkout. status and skew report SKEW when a local checkout's version differs from a version another checkout pins, or when a consumer's go.mod requires a checkout's Go module at another version than the checkout's version tag, and exit 1. check runs the model check in every local checkout affected by the change (reverse dependencies inside the workspace) and the top system with summary output; a repository's own check template (.github/engmod-check.mjs run with node, or .github/engmod-check run with go run, REQ-EMG-180) is trusted code (stated in the help and the check output; --in-process is the choice for untrusted checkouts) and runs with an allowlisted environment (PATH, HOME, Go, CUE, proxy, certificate, XDG, DOCKER_CONFIG, CI, ENGFLOW_TOOLS_HOME and ENGMOD_* variables; no API keys or other credentials) and GOWORK set to its .github/engmod-check/go.work when present and off otherwise, never the root go.work; the in-process check relies on the library's qualified-reference validation; --refresh re-fetches dependencies; --all does not warn that engmod.work.yml lacks the unchanged checkouts. bump writes inside the consumer checkout: it updates a dependency version in engmod.yml, the matching go.mod require and go.sum (go get with GOWORK=off, after validating the Go module path) and the lock together, and restores all of them on any failure; pin and unpin write .engws.yml at the root. Amended on 2026-12-15: the node wrapper .github/engmod-check.mjs as a check template and ENGFLOW_TOOLS_HOME, the machine cache of the tools it runs, in the allowlist.\nAI approved: claude-opus-5-5 2026-12-15 (ADR-EMG-301): the amendment of 2026-12-15 (ADR-EMG-072 point 5).";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-069";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-069' {
        attribute 'text' : 'String' = "While mcp server is enabled, when mcp tool call is received, the engineering model go shall return authoring assistance for an edited model document.";
        attribute 'notes' : 'String' = "model.complete returns local and imported qualified IDs (from dependencies pulled into the local cache), catalog terms, allowed enum values and relationship type pairs that match a prefix and an optional field; model.diagnose validates the model with one document's content supplied in the call and returns that document's diagnostics; dependencies resolve from the real project's workspace and module cache while the root system, its composition and its alias::ID references are taken from the submitted content, and no lock is written. Both work offline from the local cache; no central service is involved. Every composing MCP read tool (model.complete, model.diagnose, composition.resolve, trace.matrix) resolves with lock check unless ENGMOD_LOCK is set and with module cache reuse unless ENGMOD_MODULE_CACHE or ENGMOD_LOCK is set, so it never writes engmod.lock.yml and makes no registry request when the cache is warm. composition.resolve returns resolved directories relative to the workspace root, or as module@version for module cache entries, never as absolute paths.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-070";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-070' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall warn about every unconnected behavior element.";
        attribute 'notes' : 'String' = "Three warnings. behavior.event_unused names an authored behavior event that no machine transition names in on, no semantic transition lists as a trigger and no semantic relationship, flow or flow step references (catalog-only events are covered by catalog.term_unreferenced). behavior.state_unreachable names a machine state that no path of transitions leads to from the initial state of the machine (v0.11.0, ADR-EMG-038; the first-declared-state heuristic and the transitions_to relationship are gone), and a machine without transitions reports its other states. behavior.flow_step_no_onerror names a flow step with boundaryCrossing true and no onError step, at its onError path. Imported alias::ID entities are skipped.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-071";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-071' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall warn at each catalog term whose name contains an EARS expression operator.";
        attribute 'notes' : 'String' = "catalog.name_has_operator is reported once at the catalog name or alias field (catalog.<group>[i].name or .aliases[j]) of an actor, event, state, feature, mode, condition or data term that contains a standalone and, or, not, a comma or a parenthesis. Such a term cannot match in a requirement clause, because the EARS expression parser splits it at the operator, and the requirement otherwise shows only unresolved-term diagnostics. System, functional group and unit names are matched whole by EARS and are not checked.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-072";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-072' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report a multiple-response lint only for a requirement with more than one response action.";
        attribute 'notes' : 'String' = "lint.multiple_responses from ears-lint-go is dropped when the text has one shall and no semicolon, no and, or or comma comes before the first with, including or of in the response, that field list holds no then, and no list item after the first reads as a verb with its object (its second word is the, a, an, its, their, each, every or all). \"publish one world state message with UTC time, latitude, longitude and altitude\" is not reported; \"log the event and notify the operator\", \"log the event with the timestamp and notify the operator\" and \"stop all of the motors and close the valve\" still are.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-073";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-073' {
        attribute 'text' : 'String' = "When generation run is requested, the engineering model go shall warn about each control verification status that lags its existing tests.";
        attribute 'notes' : 'String' = "A control verification may name its tests in verificationRefs: inferred CODE identifiers of test declarations (CODE-<PATH>--<NAME>) or requirement IDs whose linked test entry points verify it; any other entry is the error model.invalid_control_verification_ref. verification.status_stale is a warning at the status of a control verification whose status is unset or not-run while a referenced test declaration exists in the scanned code or a referenced requirement is test linked, and at the status of a threat mitigation whose status is unset or planned while a control verification it references has such tests. The status stays authored. The AsciiDoc generation and the trace matrix both report it.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-080";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-080' {
        attribute 'text' : 'String' = "When workspace staging is requested, the engineering model go shall publish every workspace checkout into the local staging area in dependency order.";
        attribute 'notes' : 'String' = "engws stage [--version-from manifest|tag] [--serve] [--addr] writes only under <root>/.engmod/staging, never inside a checkout. registry/<module path>/ holds each CUE module as an OCI image layout with the content cue mod publish would push (source kind git: the committed files from git ls-files with VCS metadata; kind self: the directory). goproxy/ is a GOPROXY file tree (<module>/@v/<version>.info, .mod, .zip and list) for each checkout with go.mod at its top, zipped from committed files. The version is module.version from engmod.yml; with --version-from tag HEAD must be at tag v<module.version>. A checkout cue mod publish would refuse (dirty tree, no source field, module path mismatch) is reported, and then nothing is staged. A consumer pinning a family module at another version than the staged one is warned about. CUE has no file registry, so --serve loads the layouts into an in-memory read-only OCI registry on a loopback address only and serves it in the foreground until interrupted. stage prints the gate environment: CUE_REGISTRY routes for the staged modules merged with the current CUE_REGISTRY, ending in none when the current CUE_REGISTRY names no default registry so an unstaged module is never fetched from CUE's public registry (with --serve), GOPROXY=file://<staging>/goproxy,off, GONOPROXY=none, GONOSUMDB with the staged Go modules plus the current GONOSUMDB or GOPRIVATE, GOWORK=off and ENGMOD_WORK=off; no -mod flag. A file: or inline: CUE_REGISTRY configuration cannot be merged with routes, so --serve refuses it before staging; a plain stage prints no CUE_REGISTRY and runs.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-081";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-081' {
        attribute 'text' : 'String' = "When spec delta is requested, the engineering model go shall render OpenSpec spec delta text from the selected model requirements.";
        attribute 'notes' : 'String' = "engmodel.RenderSpecDelta and RenderSpecDeltaFromModel, and the engspec CLI (--model, --ids or --prefix, --capability, --modified, --out), render ## ADDED (or MODIFIED) Requirements and per requirement a ### Requirement heading (title, else ID; a repeated title names its ID), the line <ID>: <model text> with whitespace collapsed and whole-word shall and must upper-cased, so it starts with the model text under the engineering-flow consistency normalization (lower case, collapsed whitespace, no backticks or trailing period), and one #### Scenario from verificationCriteria: GIVEN, WHEN and THEN bullets when the criteria are shaped [given …,] when …, then …; otherwise WHEN the requirement is verified and THEN the criteria. Requirements without shall or must, or without verificationCriteria, are returned as warnings; an unknown ID is an error.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-082";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-082' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each assurance record whose verification links disagree.";
        attribute 'notes' : 'String' = "threat.verification_missing is a warning at a threat scenario's verificationRefs when it omits a control verification that one of its threat mitigations (threatScenarioRef) lists in verificationRefs or that names the threat in threatScenarioRefs. mitigation.verification_control_mismatch is an error at a threat mitigation verificationRefs entry naming a control verification whose controlRef is another control than the mitigation's controlRef. verification.unlinked is a warning at the verificationRefs of a control verification with method test and status pass or partial that has no verificationRefs, so no test declaration or requirement evidences it; analysis, inspection and other methods are evidenced by their evidence entries and are not reported. Imported alias::ID records are skipped. The AsciiDoc generation, the trace and model.diagnose report them through validation.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-083";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-083' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall warn at each control that the gemara evaluation log would mark for review.";
        attribute 'notes' : 'String' = "gemara.control_needs_review is a warning at a control that the Gemara L5 evaluation log gives the result Needs Review: no control verification names it in controlRef, or at least one of its control verifications has a status that needs review (partial, planned, in-progress, review, needs-review) and none failed or has an unrecognized status, since Failed and Unknown outrank Needs Review in the log's aggregate. validate.ClassifyVerificationStatus and validate.ControlNeedsReview are the one status mapping the evaluation log and the warning share. When a control without verification has a threat mitigation that references another control's verification, the message names it (\"<CV> verifies <other control>\"); for a control whose verifications need review it names them with their status. Validation emits it, so the check path (engdoc, the trace, model.diagnose) reports it without rendering Gemara.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-084";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-084' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall infer implementation coverage from trace markers in comments of build and documentation artifacts.";
        attribute 'notes' : 'String' = "The code scanner reads TRLC-LINKS, ENGMODEL-LINKS and ENGMODEL-OWNER-UNIT in # comment lines of files named Dockerfile or Containerfile or ending in .Dockerfile or .Containerfile, and in HTML comments (<!-- TRLC-LINKS: REQ-… -->, also spanning lines) that start a line outside fenced code blocks of .md and .markdown files. The markers apply to the whole file: it becomes one symbol with its file CODE identifier (CODE-<PATH>) that implements the linked requirements, never verifies them, also under tests/. Markers are optional: such a file without them yields no item and no code.missing_trlc_link. The module code scope applies, including git-ignored files and inferenceHints.exclude; an invalid requirement ID is code.invalid_trlc_link.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-085";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-085' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each accepted assurance record that lacks an owner acceptance record.";
        attribute 'notes' : 'String' = "A risk with status accepted or response accept, and a threat scenario with status accepted, must carry acceptedBy with actor (an existing ACT-* actor), date (a YYYY-MM-DD calendar date, parsed, so 2026-13-45 is rejected) and statement (the owner's own words) or decisionRef (an existing decision with status accepted whose context quotes the owner); otherwise risk.acceptance_unrecorded is an error at its acceptedBy field naming the missing parts. An acceptedBy actor, date or decisionRef that does not resolve, or a decisionRef to a decision that is not accepted, is model.invalid_acceptance (error). risk.acceptance_not_owner is a warning at the acceptedBy actor of a risk whose owner is set and differs from the actor. risk.accept_while_open is a warning at a risk status when response is accept and status is open, since the Gemara policy would otherwise list it as accepted while it is open. The Gemara policy lists a risk under risks.accepted only when its acceptance record is complete and resolves (validate.AcceptanceRefs, shared with validation) and its status is accepted, or its response is accept and its status is not open; gemara.validate (CheckGemaraModelConsistency) reports an accepted entry that does not meet this. Imported alias::ID records are skipped; the schema rejects :: in authored risk and threat scenario IDs, so a local ID cannot pose as imported. The record is an authored claim: these checks make it complete and consistent, and human review of the diff that adds it is the actual control that the owner gave it.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-086";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-086' {
        attribute 'text' : 'String' = "When workspace sync is requested, the engineering model go shall write a go workspace replace directive for each required version of a workspace go module.";
        attribute 'notes' : 'String' = "engws sync writes, next to the use entries of the family go.work, one line replace <module> <version> => ./<dir> for every Go module of a checkout listed in use and every distinct version at which any checkout's go.mod requires that module; a module no checkout requires gets no replace. go resolves the go.mod of a required version even when the module is in use, so an unpublished family module fails to build without it; an unversioned replace is rejected for a workspace module. The generated-file header and the hand-written file check are unchanged. A repository's .github/engmod-check uses its own go.work or GOWORK=off and is not affected.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-087";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-087' {
        attribute 'text' : 'String' = "While mcp server is enabled, when mcp tool call is received, the engineering model go shall return the allowed fields of each entity kind with the model authoring contract.";
        attribute 'notes' : 'String' = "validate.AuthoringRules (model.authoringContract rules) adds fieldSets, the YAML field names each entity kind accepts (risk, control, threatScenario, flowStep and the others), derived from the strict-decoding Go types, and publicationSections, the manifest publication sections (architecture, behavior, assurance, compliance, requirements, views; decisions cannot be published). fieldRules state that boundaryCrossing true needs trustBoundaryRef (model.missing_flow_boundary_ref), what behavior.event_unused counts as a use (the on of machine transitions, semantic relationship sources, targets and triggers, flow and flow step sourceRef and destinationRef, flow step ref; not properties or prose), the lint.multiple_responses field-list exemption (one shall, the list opens with with, including or of, no list item after the first starts a verb with a determiner) and that in strict EARS mode the system term is a catalog system, functional group or functional unit name or alias.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-088";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-088' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each requirement whose linked tests are all environment gated.";
        attribute 'notes' : 'String' = "A Go test entry point whose first statements include an if whose condition calls os.Getenv, os.LookupEnv or testing.Short and whose body calls t.Skip, t.Skipf or t.SkipNow is gated (the variable name, or testing.Short). A requirement linked from a test file only by gated tests carries that gate in the verification check; a trace row whose every verification is gated for it has gated true and its gates, and the summary counts it in gatedOnly and lists it in gatedOnlyRequirements. testLinked still counts it. The MCP trace.matrix summary returns gatedOnly and gatedOnlyRequirements and its rows gated.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-089";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-089' {
        attribute 'text' : 'String' = "While mcp server is enabled, when mcp tool call is received, the engineering model go shall return mcp tool result from the module model files on disk at call time.";
        attribute 'notes' : 'String' = "The server fingerprints this module's model files at load: the manifest, every document it names, the requirements and design paths, and the lock and workspace files next to the manifest (engmod.lock.yml, engmod.lock.local.yml, engmod.work.yml). Before each tools/call it recomputes the fingerprint and reloads the model when it differs; a reload that fails is returned as the call error (-32001) instead of the previous model, and the next call retries. Documents of dependencies resolved from sibling checkouts or the module cache are not fingerprinted: after editing a sibling checkout the client re-sends initialize. Only regular files up to 16 MiB are hashed; a larger file is compared by size and modification time and a non-regular file by its mode.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-090";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-090' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each requirement without an upward trace.";
        attribute 'notes' : 'String' = "No model can know it is top level, because any system may later be used by one above (decision D22, ADR-EMG-028), so every requirement traces through a capability. A requirement traces upward iff (a) it realizes a local capability or assumption of use (or is named by a deprecated capability ref), (b) it is the parent of a reqLinks entry whose child is a dependency capability (alias::CAP-*), or (c) it is derived: true with derivedRationale. Stakeholder sourceRefs do not count, and no model is exempt (inferenceHints.topLevel does not exist; the strict schema rejects it). Otherwise requirement.no_parent is reported at the requirement with a message naming exactly these three options: an error with requirementLinks strict in every model; a warning with guided (the default) only in a model that publishes a contract item or has reqLinks; nothing in a guided standalone model. A realizes target that is a requirement, an imported alias::ID, an interface entry or unknown is requirement.realizes_unknown (error). requirementLinks other than strict or guided is model.invalid_requirement_links (error). The rule needs only the child repository.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-091";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-091' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall load assumptions of use as contract items with their realizing requirements.";
        attribute 'notes' : 'String' = "contract.assumptions entries have id (AOU-*), text and optional verificationCriteria. They are published in a publication architecture list like capabilities, imported as alias::AOU-* by a composing bundle, and count as contract items: a requirement may realize them and engws bump compares their meaning between versions. Contract items are contract.provides entries of kind capability and the assumptions; interface entries are not link targets.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-092";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-092' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each requirement that realizes a published contract item without being published itself.";
        attribute 'notes' : 'String' = "contract.realizer_unpublished is an error at a requirement that realizes (through realizes or a deprecated ref) a contract item that a publication exposes, when that publication does not list the requirement under requirements. A using system compares the item with its realizers from the published content alone, so every realizer must be visible to it.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-093";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-093' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall warn at each published capability without a realizing requirement.";
        attribute 'notes' : 'String' = "contract.unrealized (warning) names a published capability with no realizing requirement. A contract entry has no ref (a model that writes one fails the load, REQ-EMG-218); the realizing requirement names the capability with realizes.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-094";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-094' {
        attribute 'text' : 'String' = "Where system composition is enabled, when model check is requested, the engineering model go shall validate each requirement link against the manifest dependency pins.";
        attribute 'notes' : 'String' = "The optional document documents.reqLinks (model/req-links.yml) holds reqLinks entries {id, parent, child, evidence, pinned {version}, status claimed|accepted, rationale, reviewedBy, reviewedOn}, strictly decoded and checked by the CUE schema (pinned.fingerprint is deprecated: still accepted for one release and ignored, REQ-EMG-118). A parent that is no local requirement, a link with neither parent nor evidence, or evidence that is no local ID is link.parent_unknown; a child that is not alias::ID of a declared dependency selected by a composition subsystem is link.child_unpublished; pinned.version other than the dependency version is link.version_mismatch (errors; the link was reviewed at another version and needs review at this one, decision D23); status claimed is link.claimed_only (warning). A dependency version may be a Go-style pseudo-version.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-095";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-095' {
        attribute 'text' : 'String' = "The engineering model go shall compare the meaning of each contract item with its realizing requirements between two versions.";
        attribute 'notes' : 'String' = "reqlinks.ItemMeaning is compact JSON {\"item\":{id,kind,text,verificationCriteria},\"realizers\":[{id,text,verificationCriteria}...]} with realizers sorted by id, every string whitespace-collapsed and trimmed, case kept, no HTML escaping and no trailing newline; the text of a capability is its note. reqlinks.SameMeaning compares two versions and reqlinks.MeaningChanges names each difference by ID (item kind, item text, item verificationCriteria, <REQ> added, removed, text, verificationCriteria). A realizers status, notes, criticality, verification methods, title, rationale, appliesTo, priority and tags are not compared: they do not change what the item obliges, and a status change must not trigger a review (decision D23). No hash is computed or recorded. A using system compares the published items and realizers (reqlinks.PublishedItems), so a change to a requirement that realizes no linked item never changes one.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-096";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-096' {
        attribute 'text' : 'String' = "Where system composition is enabled, the engineering model go shall accept a dependency version that is a release tag or a pseudo-version carrying a commit.";
        attribute 'notes' : 'String' = "The CUE #ExactVersion and ParseExactModuleVersion accept a canonical semantic version, including Go-style pseudo-versions v1.2.4-0.20261102103400-abcdef123456. A release only uses tags; engws release-check rejects pseudo-versions (REQ-EMG-103).";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-097";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-097' {
        attribute 'text' : 'String' = "Where system composition is enabled, when generation run is requested, the engineering model go shall report each requirement link whose contract item does not exist at the pinned dependency version.";
        attribute 'notes' : 'String' = "Composition evaluates each reqLinks entry against the resolved dependency without comparing content (reqlinks.EvaluateLinks, decision D23): unchanged (pin equal to the dependency pin, item published), version_mismatch (the pin differs; reported by validation, REQ-EMG-094), broken (the item does not exist at the dependency pin, also behind a stale pin; link.broken error), child_unpublished (it exists but is not a published capability or assumption of use; link.child_unpublished error), unresolved, or local: a dependency resolved from a workspace replacement is a checkout, not a version, and raises no link finding at all (no link.broken, child_unpublished or aou_unverified), so editing a child in a workspace never churns the system. The diagnostics join the composition diagnostics, so engdoc, engmod-check and model.diagnose report them, one line per link with its ID; they do not stop the lock from being written. link.suspect no longer exists.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-098";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-098' {
        attribute 'text' : 'String' = "Where system composition is enabled, when generation run is requested, the engineering model go shall report each dependency assumption of use without an evidence link and each system requirement satisfied by nothing.";
        attribute 'notes' : 'String' = "link.aou_unverified is reported for every published assumption of use of a composed dependency that no reqLinks entry with evidence names as child. requirement.unsatisfied is reported by the trace integrity check at a requirement of a model with composition subsystems that no code or test of the model links, no reqLinks entry names as parent, no allocation delegates and that is not derived. Both are errors with requirementLinks strict and warnings with guided where links apply (validate.RequirementLinkRules).";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-099";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-099' {
        attribute 'text' : 'String' = "While mcp server is enabled, when mcp tool call is received, the engineering model go shall describe requirement links in the model authoring contract.";
        attribute 'notes' : 'String' = "The authoring contract field rules describe realizes, contract.assumptions, the reqLinks document and the requirementLinks strictness, and fieldSets list contractAssumption, reqLink and reqLinkPin; the reqLinks document is listed when the manifest names it. Each composition.allocations entry is composition.allocation_deprecated (warning) and still materializes as before for one release.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-100";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-100' {
        attribute 'text' : 'String' = "When dependency bump is requested, the engineering model go shall move the pin of each requirement link whose contract item means the same at the new version and keep the pin of every other link for review.";
        attribute 'notes' : 'String' = "engws bump <repo> <alias> <version> [--allow-review] [--show] updates the pin, go.mod and lock, then compares each reqLinks entry of the consumer on the bumped alias between its pinned version and the new version, both published and resolved with the workspace off (linkreview.ItemsAtVersion; module cache verified against the registry digest, else the registry), by meaning (reqlinks.SameMeaning, REQ-EMG-095). Decision D23: the same meaning moves pinned.version to the new version (moved); a changed meaning (review, printed with the changes by ID), a pinned version that cannot be resolved (review, saying so) or an item gone at the new version (broken) keeps the old pin, so the model check reports link.version_mismatch (or link.broken) until engws review-links --accept. A link already at the new version is current. One line per link, IDs only; --show adds the item before and after. The bump is written either way; exit 1 when a link needs review, 0 with --allow-review (--allow-suspect is a deprecated alias); any failure restores engmod.yml, go.mod, go.sum, engmod.lock.yml and model/req-links.yml. link.* diagnostics do not block lock regeneration.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-101";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-101' {
        attribute 'text' : 'String' = "When link review is requested, the engineering model go shall show the child item change of each requirement link that needs review.";
        attribute 'notes' : 'String' = "engws review-links [--repo DIR] [--json] [--show] lists every link that needs review (version_mismatch, broken or claimed; linkreview.NeedsReview), composed with the workspace off (the published dependencies; a workspace checkout has no version to review), one line per link: ID, child, state, claimed, pinned and dependency version and what changed in meaning between the item at the pinned version (before) and at the dependency pin (after) by ID, or same meaning, or why it is unknown. --show adds the parent requirement text and the item with its realizing requirements before and after, changed lines marked - and +; --json gives the full reviews. Cached modules are verified against the registrys manifest digest and refetched when it differs, so a version re-staged with other content (engws stage) is seen. Exit 0 when nothing needs review, 1 otherwise. --accept LNK-ID --by ACT-ID --rationale TEXT writes into the requirement link file, editing only the touched lines (yaml.v3 node positions, comments and order kept): pinned.version (the dependency pin), reviewedBy, reviewedOn (today), rationale and status accepted, and removes a deprecated pinned.fingerprint; it refuses an actor the model does not define, an unknown link, a broken link and one whose item is not resolved at the dependency pin with the workspace off (decision D9), writing nothing. After writing it evaluates the link again and exits 1 naming the finding when it still does not pass (for example link.parent_unknown). A file it rewrites keeps its permission bits.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-102";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-102' {
        attribute 'text' : 'String' = "When contract diff is requested, the engineering model go shall classify each contract item change between two git refs with its semantic version impact.";
        attribute 'notes' : 'String' = "engws contract-diff <from-ref> <to-ref> [--repo DIR] [--json] reads engmod.yml and every document it names at each ref (git show ref:path, relative to the repository prefix; a ref that is empty or starts with - is refused), loads them with the model loader from a temporary directory (0700, files 0600), and compares the published contract items (reqlinks.PublishedItems): added, removed, changed (text, realizers) or unchanged. Impact: capability removed, capability text changed (printed as \"text changed: treated as major\"), assumption added, assumption text or verificationCriteria changed, or an item kind changed are major; assumption removed, capability added and changes of realizing requirements only are minor; anything else is patch. Exit 0, or 2 on a usage or IO error.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-103";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-103' {
        attribute 'text' : 'String' = "When release check is requested, the engineering model go shall reject a release that pins an unreleased dependency or whose tag bump is smaller than its contract diff requires.";
        attribute 'notes' : 'String' = "engws release-check [--repo DIR] [--tag vX.Y.Z] reports dependency.unreleased_pin (error) for every engmod.yml dependency or engmod.lock.yml version that is a pre-release or pseudo-version, and contract.semver_too_small (error) when the bump of the tag (--tag, else the highest release tag at HEAD) over the previous release tag (the highest release semver tag below it among the tags merged into the released commit, git tag --merged: the nearest ancestor release) is smaller than contract-diff(previous, the tag if it exists, else HEAD) requires. In v0.x (previous and tag major 0) a minor bump is major-capable and a patch bump minor-capable, so a breaking change needs a minor bump. Without a tag or a previous release tag the semver gate is skipped with a note. Exit 0 ok, 1 findings, 2 usage or IO error.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-104";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-104' {
        attribute 'text' : 'String' = "When model updated event is received, the engineering model go shall convert each deprecated allocation or contract ref into the requirement link model.";
        attribute 'notes' : 'String' = "Retired by ADR-EMG-078: engws migrate-links is removed with the allocations and contract refs it converted; engws link add writes a link (REQ-EMG-119).";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-105";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-105' {
        attribute 'text' : 'String' = "Where system composition is enabled, when generation run is requested, the engineering model go shall report the parents and children of each requirement and roll each linked system requirement up from its realizing child requirements.";
        attribute 'notes' : 'String' = "trace.Matrix rows carry parents (the contract items a requirement realizes through realizes or a deprecated ref, qualified alias::ID on a published requirement row, none for a requirement traced only by its links or derivation; stakeholder sourceRefs are not parents, D22) and children (for a requirement that is the parent of reqLinks entries: each linked child item alias::CAP-* followed by its realizing requirements alias::REQ-* at the resolved version; none for a child requirement), links (id, child, evaluated state, review status) and satisfiedBy. A requirement with no code or test of its own whose every link is accepted, evaluates unchanged and resolves to an item with realizing requirements that are all implemented (or all test linked) in their own repository trace is implemented (or test linked) with satisfiedBy links (decision D18: a claimed, version-mismatched or broken link gives satisfiedBy links-unreviewed and does not count), linksImplemented and linksTestLinked, is counted in the summary implemented and testLinked, and is no orphan. The summary counts linksNeedReview (each link that is version-mismatched, broken or claimed, once; local workspace links excluded), linksVersionMismatch, linksBroken, linksClaimed and unparented (local requirements that fail the upward-trace rule of REQ-EMG-090 where the requirement link rules apply); linksSuspect is kept as a deprecated alias of linksVersionMismatch (D23). MCP trace.matrix returns the counts, also with summaryOnly, and parents, children, links and satisfiedBy per row.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-106";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-106' {
        attribute 'text' : 'String' = "While mcp server is enabled, when mcp tool call is received, the engineering model go shall return the requirement links of the loaded model with their state and the trace of each requirement through them.";
        attribute 'notes' : 'String' = "links.list returns every reqLinks entry with id, parent, child, evidence, state (reqlinks.EvaluateLinks at the composed pins; no content comparison, D23), review status, needsReview, local (the dependency is a workspace checkout), pinnedVersion, dependencyVersion, reviewedBy and reviewedOn. links.suspect (name kept for compatibility) returns the links that need review (version_mismatch, broken, claimed) as engws review-links --json does, composed with the workspace off (published dependencies, module cache, offline): parent text, the child item and its realizing requirements before (at the pinned version) and after (at the dependency pin), and changes (the difference in meaning by ID). links.review {linkId, by, rationale?} writes nothing (model.patch refuses the link file, ADR-EMG-029), composes like engws review-links --accept with the workspace off and takes reviewedOn from the server clock: it refuses an actor the model does not define, an unknown and a broken link like engws review-links --accept, and returns the command engws review-links --accept LNK --by ACT --rationale ..., the link file path relative to the model and the line patch the command writes (pinned version, status, rationale, reviewedBy, reviewedOn, a removed fingerprint). requirements.parents {requirementId} returns realizes, parents (the realized items; sourceRefs are no upward trace, D22), sourceRefs, derived, derivedRationale, the links the requirement is parent of with state, status and the linked item (id, kind, text, qualified realizers) and children (each linked item then its realizers). requirements.get adds parents, links and children. Every tool reads only the loaded model and the dependencies it composes, with the lock checked and the module cache reused.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-107";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-107' {
        attribute 'text' : 'String' = "When generation run is requested, the engineering model go shall render the requirement link tree of a using model and the contract items of a child model without disclosing the users of the child.";
        attribute 'notes' : 'String' = "A model with reqLinks gets an AsciiDoc chapter \"Requirement Links\": for each requirement a list item, then each link it is the parent of with its state (unchanged, local, or marked *VERSION MISMATCH* with the reviewed and the dependency version, *BROKEN*, *UNPUBLISHED*) and review status (accepted, or *CLAIMED*), the linked child item alias::ID with its text, and the realizing requirements alias::REQ with their trace status in the dependency (trace.DependencyRequirementStatus), or derived with its rationale, or no requirement link; and \"Assumptions of Use\" with each dependency assumption and the links whose evidence covers it (*UNVERIFIED* otherwise). A model that publishes contract items gets \"Contract Items\": each published capability and assumption of use with its text, verification criteria and realizing published requirements (no fingerprint, D23). Only when the caller opts in (AsciiDocOptions.UsedBy, engdoc --used-by; off by default, also when a workspace is found), the render resolves an active workspace (engmod.work.yml found, the workspace not off) and a sibling replacement checkout has reqLinks onto these items through a dependency on this module path, a \"Used By\" section (item, using model id, link id, parent requirement, status) is added, computed at render time by composition.WorkspaceLinkUsers and never written into the model; a document rendered with it must not be committed into the child (D16). By default a child names no using system in AsciiDoc, Gemara or MCP output. link.* findings and the strict-mode trace findings requirement.no_parent, requirement.unsatisfied and contract.realizer_unpublished are reported but do not stop the render (D15).";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-108";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-108' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall ignore each workspace entry that leaves the workspace plus each workspace entry that another user could have written.";
        attribute 'notes' : 'String' = "The upward search for engmod.work.yml (FindWorkspaceWith with an empty mode and ENGMOD_WORK unset) refuses a world-writable file and, where the platform has file owners, a file owned by neither the current user nor root, with an error naming ENGMOD_WORK=<path> as the way to use it anyway; an explicit path is used as given. The Used By scan (composition.WorkspaceLinkUsers) reads only replacement directories inside the workspace directory (composition.PathWithin) whose manifest names no path outside its own directory (the dependency confinement, composition.dependency_path_escape), so a crafted workspace or sibling manifest cannot make a render read files elsewhere. The upward search does not stop at a git top-level: a workspace sits above sibling repositories by design.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-109";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-109' {
        attribute 'text' : 'String' = "Where system composition is enabled, when generation run is requested, the engineering model go shall report each requirement link whose recorded fingerprint uses another canonical form than the engineering model go writes.";
        attribute 'notes' : 'String' = "Retired by decision D23 (ADR-EMG-030): links record no fingerprint, so there is no canonical form to be outdated. A recorded pinned.fingerprint is not allowed by the schema (REQ-EMG-218); link.fingerprint_outdated no longer exists.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-110";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-110' {
        attribute 'text' : 'String' = "When generation run is requested, the engineering model go shall render requirement link plus contract item text without AsciiDoc passthrough.";
        attribute 'notes' : 'String' = "Text in the Requirement Links, Assumptions of Use, Contract Items and Used By sections comes partly from dependency models (another repository). Every such string is whitespace-collapsed and its passthrough forms (+++...+++, ++...++, $$...$$, pass:[...] and other pass macros) are broken with {empty}, so it renders literally and cannot emit raw HTML into the document.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-111";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-111' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each accepted requirement link without a resolving reviewer plus review date.";
        attribute 'notes' : 'String' = "A reqLinks entry with status accepted and no reviewedBy or no reviewedOn is link.review_unrecorded (error); a reviewedBy that is not an actor of the model and a reviewedOn that is not a YYYY-MM-DD calendar date are link.review_unrecorded too, at that field. A claimed link may carry neither. engws review-links --accept writes both; the check shows only that a modeled role and a date are recorded, review of the diff shows that the role gave it.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-112";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-112' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each requirement link to a capability without a parent requirement.";
        attribute 'notes' : 'String' = "A link whose child is alias::CAP-* says that the capability satisfies a local requirement, so it needs parent: link.parent_missing (error) otherwise, also when it carries evidence. A link to an assumption of use (alias::AOU-*) may have evidence instead of a parent.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-113";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-113' {
        attribute 'text' : 'String' = "While mcp server is enabled, when mcp tool call is received, the engineering model go shall write an edit of one model entity only when the edited model is valid.";
        attribute 'notes' : 'String' = "model.patch {document, id, set?: {field: value}, unset?: [field], append?: {listField: item or [items]}, remove?: {listField: value or [values]}, write?: bool} finds the one list item with that id anywhere in the document (yamledit.FindByID: top-level entities and nested ones such as flow steps; no match or two matches are errors), applies set, unset, append and remove in that order with line-preserving edits (yamledit.SetPath, UnsetPath, AppendPath, RemovePath: dotted field paths such as acceptedBy.statement, a missing field or intermediate mapping is added, a flow list stays a flow list, an object item is removed by its id, comments and every untouched line are kept), validates the whole model with the edited document exactly like model.diagnose, and returns valid, diagnostics, otherDiagnostics, parseErrors, patch (unified diff with three lines of context, git apply format) and written. The input schema is strict (additionalProperties false; field paths ^[A-Za-z][A-Za-z0-9_]*(\\.[A-Za-z][A-Za-z0-9_]*)*$; write a JSON boolean); setting or unsetting id is refused. Decision ADR-EMG-029: it is the one MCP tool that writes, and only with write true, only a valid result, only a manifest-listed document other than the manifest and the requirement link file (whose write path is engws review-links, D14), only when every manifest document resolves inside the model root after symlinks, only when the file did not change during the call, through an atomic replace that keeps the file mode.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-114";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-114' {
        attribute 'text' : 'String' = "While mcp server is enabled, when mcp tool call is received, the engineering model go shall scan the same code scope as the model check.";
        attribute 'notes' : 'String' = "The MCP code tools (coverage.strictStatus, files.forRequirement, files.forControl, files.forThreat, model.implementations, tests.*, interfaces.implementations, code.contextForTask) scan through codescan.ScanCodeScope and codescan.CodeScopeSkip, the skip function the check and the trace use (codeScanSkipper): files git does not track or would ignore (git ls-files --cached --others --exclude-standard), paths matching inferenceHints.exclude and directories of nested modules are left out. Before, the MCP scanner walked repoRoot with only a fixed list of skipped directories, so git-ignored build output (viewer/dist/assets/*.js) failed coverage.strictStatus while the check passed. inferenceHints.exclude accepts dir, dir/, dir/* and dir/** (each leaves the whole directory out), ./dir, a file path and a glob with * ? [...] within one path segment (*.gen.go), relative to the module root; a pattern matches a path and every ancestor directory of it. A pattern the scan cannot apply (empty, absolute, with .., ** other than a trailing /**, a malformed glob) is model.invalid_exclude_pattern (error) at inferenceHints.exclude[i], naming the accepted forms.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-115";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-115' {
        attribute 'text' : 'String' = "While mcp server is enabled, when mcp tool call is received, the engineering model go shall return the type of every authorable field with the authoring rules.";
        attribute 'notes' : 'String' = "validate.Rules.fieldTypes (model.authoringContract rules) gives, per fieldSets kind and in the same order, each field as {name, type, of?}: type string, bool, int, list<string>, list<object>, object or map<string,string>, derived by reflection from the strict-decoding Go types (fieldSetTypes); of names the fieldSets kind of an object or list<object> field (flow steps: flowStep; acceptedBy: acceptanceRecord; every *Evidence and *Artifact struct: evidence). fieldSets stays the list of names. The field rules also state: every flow step needs ref (model.missing_flow_step_ref) and step IDs are unique across all flows (model.duplicate_flow_step_id within a flow, semantic.duplicate_identity across flows); threatScenario stride is one string while preconditions, exploitPath, detection and controlVerification findings are lists; catalog.term_unreferenced is reported only with lintRun.mode strict and only for a term no requirement text names, whose ID no architecture, behavior, assurance, compliance, views, decisions, design or aviation string contains and whose name no other authored text contains (so a state referenced by a flow step ref is in use); and the exclude forms of REQ-EMG-114.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-116";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-116' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall warn at each acceptance record that names a decision without the owner's statement.";
        attribute 'notes' : 'String' = "risk.acceptance_by_decision_only (warning) at acceptedBy.statement of a risk or threat scenario whose acceptedBy has a decisionRef but no statement. A decision can bundle an acceptance with other choices, so the owner's own words accepting this risk belong on the risk; the message asks for acceptedBy.statement and for asking the owner about the risk by name. The record stays complete (no risk.acceptance_unrecorded) and the Gemara policy still lists the risk as accepted. Imported alias::ID records are skipped.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-117";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-117' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall warn at each assurance record whose scoring or control trace disagrees with the rest of the model.";
        attribute 'notes' : 'String' = "Three warnings (validate.assuranceConsistencyDiagnostics). risk.severity_inconsistent at the severity of each threat scenario whose (likelihood, impact) pair, compared case-insensitively, maps to more than one severity among the model's threat scenarios; the message names the other severities and their scenarios and asks for one scoring method recorded as a decision. Only threat scenarios carry likelihood, impact and severity together: a risk has likelihood, impact and residualRisk but no severity, so risks are not compared. controlVerification.risk_control_unlinked at a riskRefs entry of a control verification that names a local risk whose relatedControls omit the verification's controlRef (risk-to-control trace in both directions). threat.attack_vector_missing at the attackVectorRef of a threat scenario without one when another local threat scenario names its attack vector. Imported alias::ID records and unknown risks (reported elsewhere) are skipped.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-118";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-118' {
        attribute 'text' : 'String' = "When model updated event is received, the engineering model go shall warn at each requirement link that records a deprecated fingerprint.";
        attribute 'notes' : 'String' = "Retired by ADR-EMG-075: pinned.fingerprint was the error model.pinned_fingerprint_removed (REQ-EMG-184), not a warning; ADR-EMG-218 removed the field from the schema (REQ-EMG-218).";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-119";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-119' {
        attribute 'text' : 'String' = "When link add is requested, the engineering model go shall write a claimed requirement link with its parent, child and a pin at the dependency version.";
        attribute 'notes' : 'String' = "engws link add [--repo DIR] (--parent REQ | --evidence REQ[,REQ]) <alias::CAP-...|alias::AOU-...> [--rationale TEXT] (decision D23): the link id is LNK-<REQ>-<ALIAS> made unique; pinned.version is the dependency pin of the alias in engmod.yml; status claimed. Before writing it validates the model with the link added (parent requirement, evidence IDs, declared and composed alias, a capability link needs a parent) and composes with the workspace off to check the child is a published capability or assumption of use at the pinned version (an assumption needs evidence); it refuses a link that joins the same parent and evidence to the same child. The link is appended to the link file with every other line kept; a model without one gets model/req-links.yml and documents.reqLinks in engmod.yml. Nothing is written on refusal (exit 1).";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-120";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-120' {
        attribute 'text' : 'String' = "While mcp server is enabled, when mcp tool call is received, the engineering model go shall answer a model-reading tool for the family member checkout its repo argument names.";
        attribute 'notes' : 'String' = "Retro 1104 item 1 (decision D24). The model-reading tools (model.diagnose, model.patch, model.list, model.entity, model.complete, model.authoringContract, trace.matrix, composition.resolve, links.*, requirements.*, threats.*, verification.*, flow.detail, flows.forRequirement, graph.*, generation.*, every gemara.*) list an optional repo string in their strict input schema. The engine resolves the workspace on every call with model.FindWorkspaceWith from the server's own model directory (the upward search refuses a world-writable engmod.work.yml or one owned by another user; ENGMOD_WORK names one explicitly), so a server started before engws sync wrote engmod.work.yml sees it as soon as it exists. repo is relative to the workspace root (the directory of that file, or the server's own model directory without one) or absolute, must hold engmod.yml and must resolve inside the root after symlinks; the tool then runs on a server initialized on that engmod.yml (cached per directory, reloading its model per call), its output scrubbed relative to that checkout. Without repo the server answers for its own checkout. The file and code tools stay on the server's own checkout. The MCP bridge of engineering-flow computes the family root once at startup and confines calls to it; it must re-run that per call to benefit.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-121";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-121' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall warn at each requirement with quantitative verification criteria that only benchmarks verify.";
        attribute 'notes' : 'String' = "Retro 1104 item 6. The code scanner marks a test entry point that is a benchmark (codemap.Symbol.Benchmark: Go Benchmark* in _test.go, Rust #[bench], now also detected as a test entry point); Criterion benchmarks are plain functions and JS bench files have no test entry-point detection, so neither is classified. A requirement whose every linking test entry point, across all test files, is a benchmark has a trace row with benchmarkOnly; when its verificationCriteria contain a digit, the trace integrity check reports verification.benchmark_only (warning) at requirements[i]: a benchmark measures but asserts nothing, so add a Test that checks the value. A Test* or Fuzz* link in any file clears it. The requirement stays test linked.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-122";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-122' {
        attribute 'text' : 'String' = "When status suggestion is requested, the engineering model go shall print the status each requirement plus control verification earns from the evidence of the tree.";
        attribute 'notes' : 'String' = "Retro 1104 item 7. engws status-suggest [--repo DIR] [--tree HASH] [--json] writes nothing. The tree is the working-tree hash as engineering-flow tree-hash.mjs computes it (git add -A into a temporary copy of the index, git write-tree; the real index is unchanged), or --tree. Evidence is the trace matrix of the model (lock check, module cache reuse) and the lines of <git top level>/.engflow/red-checks.jsonl with that tree, verdict RED, failure not build and the requirement in reqs (lines without reqs are not attributed). A local requirement earns implemented when code links it (or reviewed links roll it up as implemented); verified when also a test links it that is not environment gated (Row.Gated) and not only benchmarks (Row.BenchmarkOnly) and a RED line names it, or reviewed links roll it up as implemented and test linked; else nothing. A control verification earns pass when it names at least one requirement in verificationRefs and every requirement it names earns verified; a CODE-* reference is not judged and keeps the current status. The table prints current, suggested and why per row; --json the same. Exit 0, 1 on a model or git error.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-123";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-123' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall name the term plus the catalog section of each unknown term in a requirement expression.";
        attribute 'notes' : 'String' = "Retro 1104 model findings. ears-lint reports catalog.<role>_unresolved at the same span as expr.unknown_term, the role coming from the clause position (When: event, While: state, the system term: system, and so on). Both diagnostics then say unknown term \"<term>\" in expression (or unresolved catalog term \"<term>\") and add it to catalog.<section> (or an alias of an existing entry), the section from the role (systems, actors, events, states, features, modes, conditions, dataTerms). A diagnostic without a paired role keeps its message.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-124";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-124' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report a life-cycle tier decision that disagrees with the manifest lifecycle.";
        attribute 'notes' : 'String' = "ADR-EMG-031. engmod.yml lifecycle {tier (poc, prototype, mvp, product, operational; rank 1..5), bundles (foundation, safety, security; foundation always included, bundles must be written), tierDecision, raise} is required (lifecycle.missing, ADR-EMG-061 and ADR-EMG-066; CUE #ManifestLifecycle, model.ManifestLifecycle, strict decoding). tierDecision names a decision of this model with status accepted whose text has a Tier: line (the first counts) equal to lifecycle.tier and a Bundles: line (comma separated; required) equal to the effective bundles, read case-insensitively; otherwise lifecycle.tier_decision_mismatch (error, rank 0) at lifecycle.tierDecision names the problem (no such decision, not accepted, no Tier: line, the tier or the bundles that differ). An unknown tier or bundle of a manifest built in Go is lifecycle.invalid_tier or lifecycle.invalid_bundle (the CUE schema rejects it on load). A manifest without lifecycle is the error lifecycle.missing (REQ-EMG-162); the golden test over every example model (TestExamplesGolden) records each example's diagnostics and document hashes at its declared tier, and the script that compared the repository's own model with v0.9.0 was retired in v0.11.0.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-125";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-125' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each tier-keyed diagnostic with the severity of the project tier.";
        attribute 'notes' : 'String' = "ADR-EMG-031, internal/validate/tier_policy.go. TierPolicy() is the table of tier-keyed codes with a severity per tier: D deferred (a warning with deferred true: evidence debt, reported, never failing a check), W warning or E error, a row for the safety bundle, and requiredFrom (the first tier where it is an error). ApplyTierPolicy(bundle, diags) runs at each public entry on the merged list: ValidateBundle, GenerateAsciiDoc (before the render gate and after the trace integrity check), BuildTraceMatrixFromFiles(With), engws check and the MCP diagnose, patch, trace.matrix and composition.resolve answers. It sets each tier-keyed code's severity and requiredFrom, then an open POA&M defer (REQ-EMG-129), then lifecycle.raise (exact codes or family.* patterns made errors; it never lowers). Rank-0 core codes (CoreCodes(), a closed list: model.duplicate_id, model.broken_reference, model.invalid_*, model.missing_*, code.dangling_*, composition.cycle, composition.lock_*, link.version_mismatch, link.broken, link.parent_unknown, link.parent_missing, link.child_unpublished, link.review_unrecorded, link.invalid_status, contract.realizer_unpublished, requirement.realizes_unknown, risk.acceptance_unrecorded, the structural lifecycle.* codes and aviation.ai_actor_as_credit and aviation.authority_state_unevidenced) and every code the table does not key keep their severity. Strict code linking (code.missing_trlc_link, code.invalid_trlc_link, code.scan_failed: what coverage.strictStatus reports) is W below product and E from product. It is idempotent, does not modify its input and returns the input unchanged without lifecycle. Every row is non-decreasing from poc to operational and the safety row is never lower than the base row (TestTierPolicyMonotonic). The README Life-cycle tier section holds TierPolicyMarkdown().";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-126";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-126' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report a composed dependency whose life-cycle tier is below or unknown to the tier of the system.";
        attribute 'notes' : 'String' = "ADR-EMG-034. With lifecycle in the composing system, each composed dependency (a composition subsystem resolved at its pin) is compared with its own manifest lifecycle: a child tier below the parent tier is composition.dependency_below_tier (tier keyed: D D W E E) unless a local risk recorded as accepted with a complete, resolving acceptedBy names the dependency alias in its dependencies field (preferred; each entry must be an engmod.yml dependency alias, else model.invalid_risk_dependency, error) or the composition subsystem that composes the dependency in appliesTo (older form, still honoured); the finding names both forms, the alias first; the one finding per dependency names the alias, the child and parent tiers and the system requirements whose links point into the child, in place of a requirement.unsatisfied per requirement (a linked requirement is never requirement.unsatisfied); a child without lifecycle is composition.dependency_tier_unknown (W at every tier; E from product with the safety bundle). A system without lifecycle gets neither. engws bump no longer warns about a consumer whose check pins an engine older than v0.10.0 (REQ-EMG-237: no compatibility path; engine.pin_outdated asks for the current pin).";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-127";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-127' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall apply strict requirement links from life-cycle tier mvp.";
        attribute 'notes' : 'String' = "ADR-EMG-031 amends ADR-EMG-022. The effective requirement link mode is the maximum of requirementLinks and the tier default (guided below mvp, strict from mvp): from mvp the rules requirement.no_parent, requirement.unsatisfied and link.aou_unverified apply in every model and the tier policy makes them errors (row D D E E E); with requirementLinks: strict declared they are errors at every tier, as in v0.9.0. requirementLinks: guided at mvp or above is lifecycle.requirement_links_conflict (error, rank 0) at requirementLinks; strict at poc is allowed. EffectiveRequirementLinkMode is exported.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-128";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-128' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each requirement whose status or verification falls short of the life-cycle tier.";
        attribute 'notes' : 'String' = "ADR-EMG-031. With lifecycle only: lifecycle.requirement_unapproved at requirements[i].status for status draft or proposed (row D D W E E); lifecycle.requirement_unverified for a status other than verified, rejected or retired, unset included (D D D W E); the trace integrity check reports verification.failed at requirements[i] when the linked test results roll up to failed (fail, blocked, partial or flaky) and verification.gated_only when every linked test is environment gated (both D D D W E); the safety bundle needs documents.aviation (lifecycle.aviation_profile_missing) and aviation.profile.softwareLevel (lifecycle.software_level_missing), both D D E E E. Imported alias::REQ requirements are skipped.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-129";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-129' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report a diagnostic that an open POA&M item of the project tier defers as a deferred warning naming the item.";
        attribute 'notes' : 'String' = "ADR-EMG-033. #POAMItem gains defers [{code, path?}]. A tier-keyed diagnostic or a warning is deferred (warning, deferred true, poamRef the item ID; an untiered error is never deferred) when a POA&M item with milestone tier:<project tier> (case-insensitive), status other than completed and a defers entry whose code matches (exact or family.*) and whose path is empty or equal names it; another tier's item, a completed item and another path do not. lifecycle.raise overrides a deferral. A defers entry naming a rank-0 code (or a pattern covering one) is lifecycle.poam_defers_core (error, rank 0) at poamItems[i].defers[j].code, and a rank-0 diagnostic is never deferred. The engine has no clock: an overdue item is raised by engineering-flow (tier.debt_open).";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-130";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-130' {
        attribute 'text' : 'String' = "If errors are raised only by the life-cycle tier, then the engineering model go shall render the document.";
        attribute 'notes' : 'String' = "ADR-EMG-032 extends D15 (REQ-EMG-107). In a model with lifecycle, an error whose code the tier policy keys or lifecycle.raise names (validate.RendersDespite) fails the check (HasErrors) but does not stop GenerateAsciiDoc: the document is produced for reviewers. Rank-0 codes and every other untiered error still stop the render, and link.* and the D15 trace findings keep not stopping it.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-131";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-131' {
        attribute 'text' : 'String' = "While mcp server is enabled, when mcp tool call is received, the engineering model go shall return the severity of each tier-keyed code per life-cycle tier in the authoring contract.";
        attribute 'notes' : 'String' = "validate.Rules gains tierPolicy (TierPolicy()); enums lifecycle.tier and lifecycle.bundles; fieldSets lifecycle (tier, bundles, tierDecision, raise) and poamDefer (code, path), and poamItem lists defers; field rules describe lifecycle, the deferred flag and requiredFrom, tierDecision and lifecycle.tier_decision_mismatch, lifecycle.raise, the requirementLinks conflict, the state rules, the rank-0 codes, the POA&M binding (defers, tier:<project tier>, lifecycle.poam_defers_core) and aviation.ai_actor_as_credit. engineering-flow renders the Severity by tier table of MODEL-RULES.md from it.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-132";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-132' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each aviation evidence record below the evidence floor of the life-cycle tier.";
        attribute 'notes' : 'String' = "ADR-EMG-035. Only with lifecycle: the load splits ValidateAviation into structural codes (references, duplicates, hashes, arithmetic, mismatches, aviation.authority.acceptance_missing; still load-fatal) and the state and completeness codes aviation.lifecycle.missing_category, aviation.tool.incomplete_credit_assessment and aviation.derived.incomplete_safety_feedback (model.AviationStateCode), which validation reports as tier-keyed diagnostics; without lifecycle all stay load-fatal as in v0.9.0. With the safety bundle, aviation.state_below_tier (D D E E E) names each record below the floor of the tier on the order declared < planned < executed < reviewed < accepted < authority-accepted: none below mvp; the five plans (PSAC, SDP, SVP, SCMP, SQAP) planned at mvp and reviewed from product; executions executed from product; every record accepted at operational; from product a software level A, B or C needs a coverage record of its metric (mcdc, decision, statement). not-applicable satisfies a floor only with lifecycleData rationale (new optional field). Applicability and independence stay those of the level's objectives. aviation.authority_state_unevidenced (error, rank 0) names a record in state authority-accepted with no liaison entry in authorityState authority-accepted with an authorityRecord that covers it.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-133";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-133' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each aviation assurance record that names an AI agent as the person holding the credit.";
        attribute 'notes' : 'String' = "ADR-EMG-035. With lifecycle and the safety bundle, aviation.ai_actor_as_credit (error, rank 0, every tier) at aviation.reviews.<id>.reviewer, aviation.independence.<id>.producer and .verifier, aviation.executions.<id>.producer and .verifier and aviation.approvals.<id>.approver when the value, trimmed and lowercased, is a registered engineering-flow agent (validate.AIAgentNames: architecture-review, classification-review, ef-experimenter, ef-implementer, ef-modeler, export-control-review, governance-review, operability-review, performance-review, quality-review, safety-review, security-review, verification-review; the init/installer.mjs reviewers and workers). The message says AI output is input to people, asks for the person who directed and accepted the output, and to record the agent as a tool with creditClaimed false. Generic words such as ai or agent are not matched: they can be part of a person's role name.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-134";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-134' {
        attribute 'text' : 'String' = "While mcp server is enabled, when mcp tool call is received, the engineering model go shall return what a target life-cycle tier requires that the model does not meet.";
        attribute 'notes' : 'String' = "ADR-EMG-031. engtrace --tier-gap <tier> (JSON on stdout or --out; exit 2 for an unknown tier) and MCP tier.gap {target, repo?} return TierGapReport: currentTier (empty without lifecycle), targetTier, blocking (each diagnostic of validation, composition and the trace that is an error with lifecycle.tier set to the target in memory and not an error now: code, requiredFrom, severityNow (warning or absent), deferredNow, poamRef, path, message; a lifecycle.tier_decision_mismatch that the in-memory tier causes is left out), byCode, aviationBelowFloor (safety bundle: the records below the target's evidence floor with state and floor, REQ-EMG-132) and dependencies (each composed dependency below the target tier or without one, with alias, subsystem, module, version, tier and required). It names rule codes only; engineering-flow joins them to life-cycle objective IDs. The engine also leaves .engflow (engineering-flow's local experiment state and variant worktrees) out of the MCP repository index and the composition module digest, like .git and .engmod.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-135";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-135' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall load each machine authored in a behavior document with its variables, states, initial state, final states, transitions and invariants.";
        attribute 'notes' : 'String' = "ADR-EMG-037. behavior.yml gains a first-class machines block: each machine has an id SM-*, an owner functional unit, variables (type Integer, Boolean or String, each with an initial value), states that keep their STATE-* IDs (optional final true), exactly one machine-level initial, transitions TR-* with from, to and an optional on event of behavior.events, an optional guard and an optional effect as short strings, and invariants INV-* linked to one or more REQ-* with a Boolean expression string. Strict decoding rejects unknown fields. Schema and loader land in v0.11.0 (ADR-EMG-044).";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-136";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-136' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall parse each machine expression text into a structured expression that records the position of any syntax error.";
        attribute 'notes' : 'String' = "ADR-EMG-039. One small built-in parser reads the operators and, or, not, implies, ==, !=, <, <=, >, >=, +, -, *, the assignment :=, effect lists separated by ; and the predicate in_state(STATE-ID). The result is a stored expression tree, not text. The operator table is one shared Go table used by the parser, the validator and the Quint generator. A syntax error is a diagnostic at the field with the line and column. A unary minus is the operator neg. A source over 8192 bytes or nested deeper than 64 levels is a diagnostic, not a crash (ADR-EMG-045 item 38).";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-137";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-137' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall project each loaded machine into elements of the canonical semantic model.";
        attribute 'notes' : 'String' = "ADR-EMG-037 and ADR-EMG-040. A machine becomes a state_definition, its states state_usage elements, its transitions transition relationships carrying triggers, guard and effect, and its invariants constraint_usage elements with a Boolean result feature, because the generated SysML binding gives constraint_usage no authorable expression property. The initial state and each final state are projected as succession relationships (machine_initial, machine_final). Stable model IDs are preserved, so the views need no machine-specific code; the SysML exporter renders machines with its own writer (REQ-EMG-137, ADR-EMG-045 item 18).";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-138";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-138' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall validate each machine against the machine rules.";
        attribute 'notes' : 'String' = "ADR-EMG-039 and ADR-EMG-043. Structural errors are always errors: a machine whose initial state is missing or is not one of its states (initial is a single field, so two initial states cannot be written), a final state with an outgoing transition (behavior.final_state_has_transitions), a transition whose from or to is not a state of the same machine, an on that is not a behavior event, an undeclared variable, a type mismatch, an operator not in the table, in_state naming a state of another machine, and a duplicate state, transition or invariant ID. Advisory codes follow the tier policy: behavior.machine_deadlock (a non-final state without outgoing transition), behavior.transition_nondeterministic (two transitions from one state on the same event, or both without an event, that have no guard or the same guard text), behavior.transition_no_trigger (a transition without on and without guard), behavior.invariant_unlinked (an invariant without a REQ-*).";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-139";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-139' {
        attribute 'text' : 'String' = "If behavior state is free-floating, then the engineering model go shall reject the behavior document.";
        attribute 'notes' : 'String' = "ADR-EMG-038. Every state belongs to exactly one machine and STATE-* IDs are kept. The free-floating list and the transitions_to and triggered_by relationship types are removed in v0.11.0 (ADR-EMG-044): the schema does not define them, so the loader rejects a document that still uses them with the schema error of any field or value it does not allow, at the file and line (ADR-EMG-218, REQ-EMG-218; the message of its own that named machines: is gone); there is no opt-in mode and no automatic migration. StripLegacyStateVocabulary removes them only from a model read at a git revision (REQ-EMG-216). The own model/behavior.yml of this repository is rewritten to machines (SM-MODEL-VALIDATION, SM-ARTIFACT-FRESHNESS, SM-LINK-LIFECYCLE).";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-140";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-140' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each advisory machine diagnostic with the severity of the project life-cycle tier.";
        attribute 'notes' : 'String' = "ADR-EMG-043 (OWNER decision). behavior.machine_deadlock, behavior.transition_nondeterministic, behavior.transition_no_trigger and behavior.invariant_unlinked are keyed in TierPolicy with the hygiene row DDWWE: deferred at poc and prototype (a warning with the deferred flag, the off of the owner decision), warning at mvp and product, error at operational. Structural machine errors (REQ-EMG-138) are never keyed and stay errors at every tier. The Quint requirements by tier of ADR-EMG-043 (mvp: the generated modules are fresh; product: engquint check in run mode when machines exist; operational: verify mode for machines in safety or mission flows) are enforced by the gate steps of engineering-flow, not by the engine; this repository CI runs both modes for every model with machines whatever the tier (ADR-EMG-045 item 26).";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-141";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-141' {
        attribute 'text' : 'String' = "When generation run is requested, the engineering model go shall generate one deterministic Quint module for each machine.";
        attribute 'notes' : 'String' = "ADR-EMG-040. One .qnt module per machine, byte-identical for the same model. The first line is the comment Generated by engineering-model-go from <machine ID>; do not edit. Variables are prefixed v_ and IDs are sanitised to snake_case for identifiers only; a lastTransition str variable carries the TR-* ID of the last step; every variable is assigned in every action, with explicit unchanged assignments; each invariant is a val named inv_ plus the snake case of its INV-* ID (the requirements it protects are named in a comment, and there is no combined inv_all); each state gets a reachability witness wit_<state>. Guards, effects and invariants are rendered from the expression trees with the shared operator table. New package internal/export/quint, root facade api_quint.go.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-142";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-142' {
        attribute 'text' : 'String' = "When generation run is requested, the engineering model go shall generate Quint modules with engquint generate and check them with engquint check, exiting 0 on pass, 1 on a violation, a stale or drifted module or a vacuous trace and 2 on a setup error.";
        attribute 'notes' : 'String' = "ADR-EMG-040 and ADR-EMG-041. cmd/engquint has the subcommands generate and check. The output directory is a CLI flag: manifest.cue has no generator-output configuration, and generated/quint/ is the path the scripts use. A setup error (missing quint, a version that cannot be read, missing Apalache or Java in verify mode, an unreadable model; the pinned quint version is enforced by scripts/install-quint-toolchain.sh) exits 2 and never counts as a pass.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-143";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-143' {
        attribute 'text' : 'String' = "When generation run is requested, the engineering model go shall run Quint on the TypeScript backend once for each invariant.";
        attribute 'notes' : 'String' = "ADR-EMG-040 and ADR-EMG-041. quint run --backend=typescript is mandatory: the default Rust backend downloads its binary at run time. One quint run per invariant, with --max-steps, --max-samples, --seed, --invariant and --witnesses, so a violation names one invariant. A trace of length zero (an unsatisfiable initial state) is an error, not a pass, because it checks nothing; a trace of length one (no transition is enabled in the initial state) is a deadlock warning. One witnesses run per machine reports the reachability of each state; the initial state is never reported as unreachable. The counterexample states carry lastTransition, so the report lists the TR-* IDs in order.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-144";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-144' {
        attribute 'text' : 'String' = "When generation run is requested, the engineering model go shall verify each machine in verify mode against a pre-provisioned pinned Apalache without a download at run time.";
        attribute 'notes' : 'String' = "ADR-EMG-041 and ADR-EMG-044. quint verify uses Apalache 0.62.4, provisioned beforehand under QUINT_HOME, offline, and needs Java 21 or later. If the pinned Apalache or Java is missing, engquint exits 2 with the missing item and does not fetch it. quint verify reports a deadlock as a violation, so verify runs with the Apalache option no-deadlock. Owner statement of 2026-11-12 (verbatim): \"all the tools are approved use them in CI even if you cannot install them here now.\" The pins (quint npm 0.33.1, Apalache 0.62.4 tarball sha256 8ac8488422c30d552735bae11b92a2d014d8e02e8608702acc08f9a2d8a9abb2, Temurin JDK 21) were chosen by the implementing agent and await the owner confirmation.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-145";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-145' {
        attribute 'text' : 'String' = "When generation run is requested, the engineering model go shall record each Quint result with the sha256 of its module so that a stale result is no evidence.";
        attribute 'notes' : 'String' = "ADR-EMG-041 and ADR-EMG-042. The results file holds, per machine and invariant, the verdict, the sha256 of the .qnt it was produced from, the quint version, backend, mode (run or verify), the bounds (max-steps, max-samples) and the seed. A result whose sha256 differs from the committed module is stale: it is never evidence, and check warns with the machine and invariant.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-146";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-146' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall count a passing non-stale formal result as analysis evidence for the linked requirement in the trace matrix.";
        attribute 'notes' : 'String' = "ADR-EMG-042. engquint check writes a sha-verified result into test-results/ with kind formal; internal/trace and the codescan inferred verification read it. A pass whose sha256 matches the module is analysis evidence for each REQ-* the invariant is linked to; a stale result is not evidence, and a failed result is recorded as failed, so the requirement is failed and never unverified (ADR-EMG-045 item 20). The tier policy and the verification status roll-up treat it like any other verification entry. A result is current only if the named module is a generated Quint module of that machine inside the model root (ADR-EMG-045 items 42 to 44).";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-147";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-147' {
        attribute 'text' : 'String' = "When generation run is requested, the engineering model go shall write a requirement-keyed formal entry for each Quint result into the Gemara evaluation log.";
        attribute 'notes' : 'String' = "ADR-EMG-042. Entries are keyed by requirement, so no requirement-to-control mapping is needed: a passing non-stale result is a passed entry, a failed result a failed one and a stale result a not-run one with the reason.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-148";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-148' {
        attribute 'text' : 'String' = "While mcp server is enabled, when mcp tool call is received, the engineering model go shall report requirement-level formal results in the verification tools.";
        attribute 'notes' : 'String' = "ADR-EMG-042. MCP verification.status and verification.gaps gain a requirement-level formal result of pass, failed or stale; model.authoringContract documents the machines block (fieldSets for machine, variable, state, transition and invariant, the expression operator table, the machine diagnostics and their tier rows).";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-149";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-149' {
        attribute 'text' : 'String' = "When generation run is requested, the engineering model go shall keep the generated Quint modules with the other generated artifacts and report any drift in the artifact freshness gate.";
        attribute 'notes' : 'String' = "ADR-EMG-040 and ADR-EMG-043. The modules under generated/quint/ (hard-coded in the scripts) are regenerated by scripts/validate-all.sh; the freshness gate compares the hashes before and after, so a model change without regenerated modules fails. This is the mvp-tier Quint requirement.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-150";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-150' {
        attribute 'text' : 'String' = "When generation run is requested, the engineering model go shall report code health smells for each function of Go, Rust, TypeScript, JavaScript and Python source files.";
        attribute 'notes' : 'String' = "ADR-EMG-046, ADR-EMG-047. The named codes are health.complex_method, health.large_method, health.deep_nesting, health.bumpy_road, health.complex_conditional, health.excess_arguments, health.primitive_obsession, health.brain_method, health.large_assertion_block and health.duplicated_assertion_block. Thresholds, decision points and assertion statements per language are in ADR-EMG-047. A smell that cannot be computed for a language (primitive_obsession needs known types, so never for JavaScript) is reported as unsupported for that language and never as a silent zero. Anonymous closures count toward their enclosing function. The analysis is our own and is not CodeScene Code Health.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-151";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-151' {
        attribute 'text' : 'String' = "When generation run is requested, the engineering model go shall compute an explainable code health score from 1.0 to 10.0 for each source file.";
        attribute 'notes' : 'String' = "ADR-EMG-048. The score starts at 10.0 and each smell deducts its weight times a severity factor (warn 1, high 2); per-function deductions combine with diminishing returns (worst counts fully, next times 0.5, the rest times 0.25 with the whole tail counted at most 2.0 points, ADR-EMG-059); the result is clamped to 1.0..10.0 with one decimal. Bands: green at 8.0 or above, yellow at 4.0 or above, red below 4.0 (OWNER). The weights table is versioned (scoringVersion 2 since the capped tail; an imported report of version 1 or 2 is read as it is) and published in the report. Test files are scored separately and are excluded from production roll-ups by default. The score is our own and is never presented as a CodeScene score.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-152";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-152' {
        attribute 'text' : 'String' = "When generation run is requested, the engineering model go shall roll up file code health scores along the traceability of the model.";
        attribute 'notes' : 'String' = "ADR-EMG-049. A functional unit is the LOC-weighted mean of its files plus its worst file, attributed by the file-level ENGMODEL-OWNER-UNIT marker (one value per file). A requirement is reached through the TRLC-LINKS of marker-linked symbols (Symbol.Implements), joined to functions by path and line range, and reports its findings and the worst score of the files of those functions (a function has no score of its own). The project roll-up is the LOC-weighted mean, the worst performer and the count per band.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-153";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-153' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall validate the manifest health block including exclude, thresholds, overrides and waivers.";
        attribute 'notes' : 'String' = "ADR-EMG-051. The health block is optional below product and required at product and operational (REQ-EMG-165). exclude uses the dialect of inferenceHints.exclude (path.Match per segment, only a trailing /**), not gitignore semantics. thresholds name known codes with warn and high values that are ordered; overrides apply thresholds by path; a waiver is {code, path, function, decision}. Unknown keys and malformed shapes are rejected by the CUE contract and the loader; unknown codes, unordered thresholds and exclude patterns outside the dialect are the errors model.invalid_health_exclude, model.invalid_health_threshold, model.invalid_health_override and model.invalid_health_waiver of validation, each naming the field.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-154";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-154' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall require each code health waiver to cite an existing accepted decision.";
        attribute 'notes' : 'String' = "ADR-EMG-051 and ADR-EMG-052. health.waiver_unjustified is an error at every tier and is untiered: the cited decision is missing or its status is not accepted (the acceptance reference check of the model is reused). health.waiver_unused follows the debt row (a warning up to mvp, an error from product): the waiver matches no finding, so it can be removed. A waiver whose decision is not accepted waives nothing in scan and check. A waiver suppresses one code for one function in one file and is listed in the report as waived, never silently dropped.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-155";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-155' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report code health findings in enghealth reports with the severity of the project life-cycle tier.";
        attribute 'notes' : 'String' = "ADR-EMG-052 (OWNER decision). Debt findings (every health smell code) are warnings up to mvp and errors at product and operational, the row WWWEE (WWEEE with the safety bundle; ADR-EMG-057). health.regression, a new or worsened high finding against the base revision, is keyed in TierPolicy with the row WWWEE: a warning below product, an error from product, and from mvp with the safety bundle (row WWEEE). health.waiver_unjustified is an untiered error and health.waiver_unused follows the debt row. lifecycle.raise with health.* stays the owner escape hatch that makes debt blocking at a lower tier. Smell findings, regressions, unused waivers and stale baseline entries exist only in enghealth reports (internal/health imports internal/validate, so validation cannot emit them); validation reports only the configuration and waiver diagnostics of the health block.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-156";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-156' {
        attribute 'text' : 'String' = "When generation run is requested, the engineering model go shall classify each code health finding against a base revision of the working tree.";
        attribute 'notes' : 'String' = "ADR-EMG-053. Findings are keyed by (path, qualified name, code). The base file is read with git show as raw bytes, never a checkout; renames come from git diff -M --name-status, and a renamed function with the same body hash is not new. New means absent at base; worsened means the metric grew past a higher severity or by at least 20 percent; otherwise existing. Existing debt never fails enghealth check (enghealth scan --fail-on-error does fail on an error finding that is neither waived nor baselined). In an empty repository (no base commit) every finding is new and the check warns. In a shallow clone whose base revision is missing the check fails with a setup error (exit 2), because a silent pass would hide regressions. git runs with an allow-listed environment (PATH, HOME, LANG, LC_ALL, TMPDIR and GIT_CEILING_DIRECTORIES, which only stops the repository search above the directories it lists) and the user and system configuration off.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-157";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-157' {
        attribute 'text' : 'String' = "When generation run is requested, the engineering model go shall write the code health report in the neutral format engmod-health/1.";
        attribute 'notes' : 'String' = "ADR-EMG-050. The report is also exported as SARIF 2.1.0, and the roll-up of the unit, requirement and project levels is ADR-EMG-049. The HealthReport JSON carries the schema string engmod-health/1 and is described by a published JSON Schema document that a test validates reports against. The SARIF 2.1.0 export is new code with no precedent in the repository. A report that conforms to engmod-health/1 can be imported in place of the built-in analysis: this is the seam for another engine behind an Engine interface. There is no CodeScene adapter.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-158";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-158' {
        attribute 'text' : 'String' = "When generation run is requested, the engineering model go shall run code health analysis with enghealth scan, check and baseline, exiting 0 when ok, 1 on blocking findings and 2 on a setup error.";
        attribute 'notes' : 'String' = "ADR-EMG-046, ADR-EMG-052 and ADR-EMG-053. cmd/enghealth has the subcommands scan (report and roll-ups; it exits 1 only with --fail-on-error and an error finding that is neither waived nor baselined), baseline (write and --check the committed baseline) and check (delta between a base revision and the working tree, with the blocking decision of the tier policy). A setup error (unreadable model, missing base revision, unreadable or non-conforming imported report, a path outside the repository) exits 2 and never counts as a pass.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-159";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-159' {
        attribute 'text' : 'String' = "When generation run is requested, the engineering model go shall cache the code health result of each file by content hash and produce deterministic output.";
        attribute 'notes' : 'String' = "ADR-EMG-054. The cache lives under .engmod/cache/health, keyed by the sha256 of the file content, the language, the thresholds and scoringVersion; a changed key is a miss. Output is sorted, and a committed report holds no timestamps and no absolute paths. The cache key also holds the path, the engine name and version and a key-layout version. The cache is used by check and by scan (--no-cache turns it off), it is off by default when CI is set, and it is refused when files under .engmod are tracked by git (an unprotected cache entry could hide a finding). Target: a check of one changed file under 1 s when warm (measured 0.2 to 0.4 s in the dogfood report, in git at c0ee5a0:docs/code-health-dogfood.md).";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-160";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-160' {
        attribute 'text' : 'String' = "The engineering model go shall produce byte-identical validation diagnostics plus generated documents for a model without a health block at the tiers below product.";
        attribute 'notes' : 'String' = "ADR-EMG-046 and ADR-EMG-052, narrowed by ADR-EMG-066. Code health is opt-in through the manifest health block below product; at product and operational the block is required (REQ-EMG-165) and its absence is the error health.block_missing. Below product and without the block, validation reports no health.* diagnostic and the generated documents carry no health section; the tier policy table and the authoring contract are the same for every model.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-161";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-161' {
        attribute 'text' : 'String' = "When generation run is requested, the engineering model go shall treat a finding listed in the committed health baseline as accepted debt.";
        attribute 'notes' : 'String' = "ADR-EMG-059. The manifest health.baseline names a file and an accepted decision. A finding in the file, matched by path, qualified function name and code, is reported as baselined: it counts toward the score and is neither an error nor counted by --fail-on-error. A baseline entry that matches no finding is health.baseline_stale (a warning up to mvp, an error at product and operational, ADR-EMG-263), so the baseline can only shrink. health.baseline_unreadable is an untiered error for a missing or malformed file. A new or worsened high finding (health.regression) is never baselined. enghealth baseline write creates the file and --check verifies it.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-162";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-162' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report the error lifecycle.missing for a model without a lifecycle block.";
        attribute 'notes' : 'String' = "ADR-EMG-061 and ADR-EMG-066. lifecycle.missing is a rank-0 code: no tier, raise entry or POA&M defers entry changes it. The library functions that load a model stay lenient so that embedding tools can report; validation and every command line tool error. Remedy: run the ef-tier-up skill.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-163";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-163' {
        attribute 'text' : 'String' = "If lifecycle block is incomplete, then the engineering model go shall report an error.";
        attribute 'notes' : 'String' = "ADR-EMG-061 and ADR-EMG-066. lifecycle.bundles_missing, lifecycle.tier_decision_missing and lifecycle.tier_decision_mismatch. The default of Foundation for a missing Bundles line is removed. Each error carries the remedy of the ef-tier-up skill.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-164";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-164' {
        attribute 'text' : 'String' = "If required switch has a wrong value, then the engineering model go shall report an error.";
        attribute 'notes' : 'String' = "ADR-EMG-061 and ADR-EMG-066. model.requirement_links_missing, lint.mode_missing, lint.mode_invalid and lint.mode_guided_at_tier. Guided is allowed only below mvp. The mode is read case-insensitively.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-165";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-165' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report health.block_missing at the tiers product plus operational for a manifest without a health block.";
        attribute 'notes' : 'String' = "ADR-EMG-061 and ADR-EMG-066. The baseline file stays optional because a model without debt needs none. Remedy: the ef-tier-up skill writes the block with its debt list, then enghealth baseline write.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-166";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-166' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report model.unsupported_schema_version with a remedy for a missing or unsupported schemaVersion.";
        attribute 'notes' : 'String' = "ADR-EMG-061 and ADR-EMG-066. The loader error and the diagnostic both carry the remedy: set schemaVersion 2 at the top of the file (an upgrade command is planned in engineering-flow and is not named until it exists). The loader checks schemaVersion in Go before the CUE contract for every document type, so a missing version and a version other than 2 get the remedy, not a CUE conflict message.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-167";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-167' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report model.id_missing for an empty model identifier.";
        attribute 'notes' : 'String' = "ADR-EMG-061 and ADR-EMG-066. The projection helper keeps its deterministic default for library use; validation errors. Remedy: set module.modelId.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-168";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-168' {
        attribute 'text' : 'String' = "When generation run is requested, the engineering model go shall print the remedy of a required-switch diagnostic and carry it in the structured output.";
        attribute 'notes' : 'String' = "ADR-EMG-061 and ADR-EMG-066. validate.Diagnostic has a remedy field; every command line tool prints a fix line from one helper; JSON and MCP outputs carry the field; the authoring contract (v7) lists the required switches with their codes and remedies; the README table is generated from the same list.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-169";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-169' {
        attribute 'text' : 'String' = "The engineering model go shall keep a remedy for every required-switch code in one table that an inventory test compares with the codes in both directions.";
        attribute 'notes' : 'String' = "ADR-EMG-061 and ADR-EMG-066. TestRequiredSwitchesHaveRemedies triggers each required code from a complete bundle with one switch removed and compares the codes with the remedy table in both directions.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-170";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-170' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report a source file whose owner unit marker is missing or names no functional unit.";
        attribute 'notes' : 'String' = "ADR-EMG-069. code.owner_unresolved is reported once per file, row WWWEE. Test files, generated files (a Code generated header or an at-generated tag in the first 10 lines) and files owned by an alias are left out. The remedy names the ef-code-linking skill.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-171";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-171' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report a model link marker that names a requirement or a catalog term instead of a model element.";
        attribute 'notes' : 'String' = "ADR-EMG-069. code.model_link_kind_mismatch, row WWWEE. KnownModelIDs stays as it is and a second view maps each identifier to its kind. A requirement belongs in the trace link marker of the requirement, not in the model link marker.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-172";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-172' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report an event-driven or state-driven requirement that no machine invariant or applies-to element models.";
        attribute 'notes' : 'String' = "ADR-EMG-069. behavior.requirement_unmodeled, row DDWWE. The requirement pattern comes from the EARS lint; a complex requirement that has a While clause (precondition) or a When or If clause (trigger) in the parse counts as event-driven or state-driven, one of Where clauses only does not. Only a model that declares at least one machine is asked, and retired, rejected and derived requirements are exempt.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-173";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-173' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report a machine without an invariant and an invariant without a current formal result.";
        attribute 'notes' : 'String' = "ADR-EMG-069. behavior.machine_unverified, row DDWWE. A pass or fail result counts as current and a stale or not-run result does not. Without an evidence file only the missing invariant is reported.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-174";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-174' {
        attribute 'text' : 'String' = "The engineering model go shall keep every model link marker stacked above one declaration.";
        attribute 'notes' : 'String' = "ADR-EMG-069. The scanner accumulated stacked trace link lines and overwrote stacked model link lines, so a second line hid the first and element to code coverage would have missed links. Both now accumulate, in the order written, without duplicates.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-175";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-175' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each functional unit plus machine plus software interface that no source code names.";
        attribute 'notes' : 'String' = "ADR-EMG-069. code.unit_unlinked, code.machine_unlinked and code.interface_unlinked, row DDWEE. An element counts as named when an owner marker, a model link marker or a trace part marker in scanned non-test source carries its identifier. Actors, attack vectors, trust boundaries, threat scenarios, assumptions, out-of-scope entries, risks, POA&M items, deployment targets, decisions, catalog terms, views and imported alias elements are never asked. A model without a code root is not asked.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-176";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-176' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall accept a recorded exemption for a model element that is deliberately not implemented in this repository.";
        attribute 'notes' : 'String' = "ADR-EMG-069. codeCoverage.exempt in engmod.yml is a list of an element identifier, a reason and an accepted decision, shaped like a health waiver. A missing or unaccepted decision is the untiered error code.exemption_unjustified, and an exemption that matches no unlinked element is code.exemption_unused (a warning, an error at product and operational, ADR-EMG-263).";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-177";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-177' {
        attribute 'text' : 'String' = "The engineering model go shall accept a list of requirements on every machine state, transition and event.";
        attribute 'notes' : 'String' = "ADR-EMG-069. The optional requirements field on a machine state, a machine transition and an event names the requirements the element exists for, like the requirements field of an invariant. An unknown requirement identifier is the same dangling reference error an invariant gets, and an unknown key is still rejected.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-178";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-178' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each machine state plus transition plus event that lists no requirement.";
        attribute 'notes' : 'String' = "ADR-EMG-069. behavior.state_unlinked, behavior.transition_unlinked and behavior.event_unlinked, row DDWWE. Only a model that declares at least one machine is asked, only events that a machine transition uses are asked, and an imported alias machine is skipped. The element is linked only by its own requirements list; an invariant of the machine does not link it. The remedy names the ef-behavior skill.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-179";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-179' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report a composition lock whose schema version is not the current one.";
        attribute 'notes' : 'String' = "ADR-EMG-072, removal plan phase 1. composition.lock_schema_outdated is a core error: the lock file schema version is read and compared with the version the engine writes, and an older or missing version is an error whose remedy names engws bump and engws sync instead of a mode that still works. Before this the version was never checked.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-180";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-180' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report a repository check template that cannot take the workspace root instead of checking the repository with the library.";
        attribute 'notes' : 'String' = "ADR-EMG-072, removal plan phase 1. engine.check_template_stale replaces the silent fallback of engws check to the in-process library: a repository whose check template lacks workspace root support is reported with the remedy to upgrade the check template with engflow upgrade, and it is not checked by another route. The check template is .github/engmod-check.mjs, the node wrapper of the current engineering-flow template that runs the engflow tools the repository pins, used when its source names --workspace-root and run with node; else .github/engmod-check, the Go directory of older templates, used when it has a go.mod and a Go source that names the flag and run with go run. Both routes get the same arguments (model, code root ., workspace root, --summary when the template names it) and the same allowlisted environment (REQ-EMG-068); engine.pin_outdated reads only the go.mod of the Go directory. A repository with neither template that takes the flag is checked by the library only when the caller names the in-process option. Amended on 2026-12-15: the node wrapper route, because engws check reported every project of the engineering-flow template 0.19 and later as engine.check_template_stale.\nAI approved: claude-opus-5-5 2026-12-15 (ADR-EMG-301): the node wrapper route of the amendment of 2026-12-15 (ADR-EMG-072 point 5).";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-181";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-181' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report an engine pin of a repository that is older than the engine that checks it.";
        attribute 'notes' : 'String' = "ADR-EMG-072, removal plan phase 1. engine.pin_outdated compares the engineering-model-go version in the go.mod of the Go directory .github/engmod-check with the engine version of the running binary and reports an older pin with the remedy to bump the pin. An unparsable version or a local replacement is not compared. Amended on 2026-12-15 (ADR-EMG-072 point 5): when engws check runs the node wrapper .github/engmod-check.mjs instead, nothing is compared, because the wrapper has no go.mod; its engine is the one of the engflow tools release that .github/engflow.json pins, and how that pin is compared is an open item of ADR-EMG-072.\nAI approved: claude-opus-5-5 2026-12-15 (ADR-EMG-301): the scope of the amendment of 2026-12-15 (ADR-EMG-072 point 5).";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-182";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-182' {
        attribute 'text' : 'String' = "The engineering model go shall provide one name for every argument of every tool and command.";
        attribute 'notes' : 'String' = "ADR-EMG-073, removal plan phase 3. The aliases of the tool arguments (id for the typed identifier arguments, reqId, name, q, file, env, left, right, task, leftSchemaRef, rightSchemaRef, leftInterfaceId, rightInterfaceId, path for document), the duplicate tool entities.list, the deprecated flag --allow-suspect of engws and the flag --out of engoscal are removed. An old name is rejected by the strict argument check like any unknown argument. The model fields BaseCatalogRef and Compatibility, the trace summary counters Verified and LinksSuspect and the unused inert code source literals are removed.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-183";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-183' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report a dependency without a declared tier as an error and report an incomplete aviation assessment and an unreferenced catalog term by tier.";
        attribute 'notes' : 'String' = "ADR-EMG-074, removal plan phase 5. composition.dependency_tier_unknown is a core error at every tier (a dependency that declares no life-cycle tier cannot be compared with this system). The aviation codes incomplete_credit_assessment and incomplete_safety_feedback are errors from mvp, like the other aviation floors. catalog.term_unreferenced is a warning below product and an error from product, so a strict catalog is not left with unused vocabulary at the tiers that require clean models.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-184";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-184' {
        attribute 'text' : 'String' = "If model declares a removed field, then the engineering model go shall reject the removed field with an error that names the remedy.";
        attribute 'notes' : 'String' = "Retired by ADR-EMG-218 (REQ-EMG-218): the decode-only fields and their codes model.pinned_fingerprint_removed and model.provides_ref_removed are removed; a model that writes pinned.fingerprint or a contract ref fails the load with the schema error of any field the schema does not define. It was ADR-EMG-075, removal plan phase 4.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-185";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-185' {
        attribute 'text' : 'String' = "If requirements apply is unsafe, then the engineering model go shall refuse to write the requirements document.";
        attribute 'notes' : 'String' = "The apply takes an exclusive lock on the requirements document before it plans, refuses a candidate with blocking diagnostics and re-reads the document immediately before the atomic write, so no change is lost and a refused run writes nothing. The re-read refusal (requirements changed while delta was being planned) has no test: the lock already excludes every other run of this tool, so only an editor changing the file between planning and the write can reach it, and a test needs a seam in the code that was not added. It is defence in depth that the machine models and the verification debt of this requirement records. SM-REQUIREMENTS-DELTA models these guards and its invariants (written implies a valid candidate and an unchanged source) fail when a guard is removed.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-186";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-186' {
        attribute 'text' : 'String' = "When release check is requested, the engineering model go shall reject a release whose changelog entry declares a breaking release without a greater model schema version than the previous release.";
        attribute 'notes' : 'String' = "ADR-EMG-077. engws release-check reads the CHANGELOG section of the tag, and when it contains the words Breaking release it loads the manifest at the previous tag and reports release.schema_version_not_bumped (error, untiered) unless the schemaVersion of the head manifest is greater. A model whose schemaVersion is older than the engine supports is model.unsupported_schema_version with the remedy, so a model written for an earlier release fails on its version first. Reading the previous tag is the only place an older schema version is accepted: the copy read for the contract diff is stamped with the current version in a temporary directory.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-187";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-187' {
        attribute 'text' : 'String' = "The engineering model go shall provide requirement links as the only way to trace a requirement to a requirement of another model.";
        attribute 'notes' : 'String' = "ADR-EMG-078, removal plan phase 4. composition.allocations and the delegation built on them, and engws migrate-links, are removed. A model that carries composition.allocations fails the load with the schema error field not allowed (REQ-EMG-218, ADR-EMG-218; it was the untiered error model.allocations_removed). The trace summary keeps the delegated count that links produce; hardware allocation relationships of the semantic model are not touched.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-188";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-188' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report a Go state-like type that no machine models without a comment that explains it.";
        attribute 'notes' : 'String' = "ADR-EMG-070. code.state_candidate_unlinked, row DDWWE with the error at operational only for the narrow rule. A candidate is a Go named type with three or more constants of that type, a struct field of that type and an assignment to that field in non-test code. Names ending in Kind, Severity, Format, Type, Reason, Mode and Option are never reported. A candidate is cleared by naming a machine or one of its states or transitions in a model link marker on or within three lines above the declaration, or by the comment ENGMODEL-NOT-A-STATE: followed by a reason of at least 20 characters that is not a placeholder. A suppression with no reason is the untiered error code.state_suppression_unreasoned and a suppression on a declaration that is not a candidate, or that is linked, is code.state_suppression_unused (row WWWEE, ADR-EMG-263). Go is the only language.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-189";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-189' {
        attribute 'text' : 'String' = "When go api call is received, the engineering model go shall list every authored entity of the model with its kind, document, parent and fields and every reference between entities.";
        attribute 'notes' : 'String' = "ADR-EMG-079. BuildEntityIndex reads the bundle documents generically, so a kind that a later schema adds is listed without a code change. A reference is a field that holds exactly another entity ID, an ID inside prose, containment (a machine contains its states) or a typed behavior relationship. The order is deterministic.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-190";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-190' {
        attribute 'text' : 'String' = "When go api call is received, the engineering model go shall report the difference of a model between two revisions with the entities added, removed and changed.";
        attribute 'notes' : 'String' = "ADR-EMG-079. engws model-diff FROM [TO] reads each side with the loader that tolerates earlier schemas, compares fields by stable ID, and never writes to the repository. A ref that git could read as an option and an unknown ref are usage errors (exit 2).";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-191";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-191' {
        attribute 'text' : 'String' = "When go api call is received, the engineering model go shall report the trace change of each requirement between two revisions.";
        attribute 'notes' : 'String' = "ADR-EMG-079. A requirement is traced when code or a verification links it. A requirement removed in the later revision is not reported. A trace that cannot be computed on one side is recorded as the trace error of the diff and does not fail the entity diff; engws model-diff --no-trace skips the code scan.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-192";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-192' {
        attribute 'text' : 'String' = "When go api call is received, the engineering model go shall list every named declaration of the code scope with its kind, language, path and lines.";
        attribute 'notes' : 'String' = "ADR-EMG-080. ListCodeDeclarations reads the files of the model code scope (git-ignored files, inferenceHints.exclude and nested modules left out) with the tree-sitter readers of the trace scan, whether or not a trace marker is attached, and FindCodeDefinitions ranks the candidates a use may refer to by closeness. Names are matched exactly; scopes, imports and overloads are not resolved, so a result is a candidate.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-193";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-193' {
        attribute 'text' : 'String' = "When go api call is received, the engineering model go shall list every catalog term with the requirements that name it and the entities that reference it.";
        attribute 'notes' : 'String' = "ADR-EMG-080. A requirement names a term when the term name or an alias occurs in its text on word boundaries, the rule of the EARS lint; an entity references a term when a field holds its ID or its prose mentions the ID.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-194";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-194' {
        attribute 'text' : 'String' = "When go api call is received, the engineering model go shall return one bundle with the manifest and every model document that a manifest path or a git revision names.";
        attribute 'notes' : 'String' = "ADR-EMG-081. LoadBundle reads engmod.yml and each document it names; LoadBundleAtRef reads the committed documents of a revision of a repository with the loader that tolerates earlier schemas. The bundle is a snapshot: the engine never refreshes it (SM-GO-BUNDLE-SESSION). The manifest file must be named engmod.yml.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-195";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-195' {
        attribute 'text' : 'String' = "When go api call is received, the engineering model go shall return the diagnostics of a bundle with a stable code, a severity, a message and a model path for each finding.";
        attribute 'notes' : 'String' = "ADR-EMG-081. ValidateBundle does not fail: a model with errors still returns its diagnostics and the consumer reads the severity. A bundle of a model with dependencies is validated after the published entities of the dependencies are merged into it (FLOW-GO-COMPOSE-AND-LINK); without them every alias::ID reference is reported.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-196";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-196' {
        attribute 'text' : 'String' = "When go api call is received, the engineering model go shall return the entity index of a bundle with the kind, document, parent and fields of each entity and each reference between entities.";
        attribute 'notes' : 'String' = "ADR-EMG-081. BuildEntityIndex is the Go API of the behavior REQ-EMG-189 states; it reads the bundle only and writes nothing. The root-package tests TestBuildEntityIndex* (api_diff_test.go) call it through the facade.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-197";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-197' {
        attribute 'text' : 'String' = "When go api call is received, the engineering model go shall return the difference of a model between two revisions with the entities added, removed and changed.";
        attribute 'notes' : 'String' = "ADR-EMG-081. DiffModels takes a ModelDiffRequest and DiffEntityIndexes compares two indexes the consumer already holds. The behavior is REQ-EMG-190 and REQ-EMG-191; the root-package tests TestDiffModels*, TestDiffEntityIndexesThroughTheFacade and TestDiffTraceMatricesThroughTheFacade (api_diff_test.go, api_trace_test.go) call them through the facade.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-198";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-198' {
        attribute 'text' : 'String' = "When go api call is received, the engineering model go shall return the trace matrix of a model with the code, tests and verifications of each requirement.";
        attribute 'notes' : 'String' = "ADR-EMG-081. BuildTraceMatrixFromFiles takes the manifest path, the requirements path and the code root, scans the code and returns the matrix with the findings of the scan. The root-package test TestBuildTraceMatrixFromFilesRowsOrphansAndFindings (api_trace_test.go) calls it through the facade.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-199";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-199' {
        attribute 'text' : 'String' = "When go api call is received, the engineering model go shall return every named declaration of the code scope of a bundle with its kind, language, path and lines.";
        attribute 'notes' : 'String' = "ADR-EMG-081. ListCodeDeclarations applies the code scope of the model under a root directory; CodeDeclarationsOf reads one source text. The behavior is REQ-EMG-192.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-200";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-200' {
        attribute 'text' : 'String' = "When go api call is received, the engineering model go shall return the candidate declarations of a name used in a file ranked by closeness to that file.";
        attribute 'notes' : 'String' = "ADR-EMG-081. FindCodeDefinitions reads a declaration list and resolves no scope, import or overload, so a result is a candidate. The behavior is REQ-EMG-192.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-201";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-201' {
        attribute 'text' : 'String' = "When go api call is received, the engineering model go shall return every catalog term of a bundle with the requirements that name it and the entities that reference it.";
        attribute 'notes' : 'String' = "ADR-EMG-081. CatalogUsage reads the bundle only. The behavior is REQ-EMG-193; the root-package tests TestCatalogUsage* (api_catalog_test.go) call it through the facade.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-202";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-202' {
        attribute 'text' : 'String' = "When go api call is received, the engineering model go shall return the composed system of a model with its resolved dependencies and the diagnostics of the composition.";
        attribute 'notes' : 'String' = "ADR-EMG-081. GenerateCompositionFromFileWith takes ResolutionOptions for the lock mode (check or write), the module cache mode (reuse or refresh) and the workspace mode, and BuildCompositionProjection returns the published entities of the result. The root-package tests TestGenerateCompositionFromFileWith* (api_composition_test.go) call the first through the facade.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-203";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-203' {
        attribute 'text' : 'String' = "When go api call is received, the engineering model go shall return the contract items of a bundle with the realizing requirements of each item.";
        attribute 'notes' : 'String' = "ADR-EMG-081. ContractItemsFromBundle returns the items by ID and SortedContractItemRealizers puts the realizers of one item in a stable order. The root-package tests TestContractItemsFromBundle* and TestSortedContractItemRealizersReturnsASortedCopy (api_reqlinks_test.go) call them through the facade.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-204";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-204' {
        attribute 'text' : 'String' = "When go api call is received, the engineering model go shall return the status of each requirement link of a bundle against the contract items of its dependencies.";
        attribute 'notes' : 'String' = "ADR-EMG-081. LinkDependencies turns a composed system into the dependencies and EvaluateRequirementLinks returns one status for each link. The behavior is the requirement links of REQ-EMG-097; the root-package tests TestEvaluateRequirementLinks* (api_reqlinks_test.go) call the evaluation through the facade.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-205";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-205' {
        attribute 'text' : 'String' = "When go api call is received, the engineering model go shall return the requirement links that the other checkouts of a workspace hold on the contract items of a bundle.";
        attribute 'notes' : 'String' = "ADR-EMG-081. WorkspaceLinkUsers reads the sibling checkouts of the workspace its mode selects and never writes; a sibling that does not load is skipped. Its behavior is REQ-EMG-107; the root-package test TestWorkspaceLinkUsersReturnsTheLinksOfTheSiblings (api_composition_test.go) calls it through the facade.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-206";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-206' {
        attribute 'text' : 'String' = "When go bundle load failed event is raised, the engineering model go shall return the error of the load and an empty bundle.";
        attribute 'notes' : 'String' = "ADR-EMG-081. LoadBundle and LoadBundleAtRef return the zero bundle with an error when a document is missing, does not decode or breaks the schema, so a consumer never holds a part of a model (SM-GO-BUNDLE-SESSION). The root-package test TestLoadBundleFailureReturnsAnErrorAndAnEmptyBundle (api_diff_test.go) checks the errors and the empty bundle through the facade.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-207";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-207' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each architectural dependency that names no interface.";
        attribute 'notes' : 'String' = "ADR-EMG-085, architecture.dependency_without_interface, one diagnostic at authoredArchitecture.mappings[i] naming the type, both ends and the fix. A dependency is a relationship of type depends_on, calls, publishes, subscribes, reads, writes, streams, implements or interacts_with between functional units, functional groups, actors, referenced elements, hardware items or alias::ID elements of a composed dependency; it names an interface when an end is an interface that has an owner or is a published alias::IF-*, or when a hardware interface connects two hardware items. Containment, self dependencies, other relationship types and data object or deployment target ends are not asked. The tier policy row is WWWEE: a warning at poc, prototype and mvp, an error at product and operational, and the warning without a tier decision.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-208";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-208' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each interface that no data object is sent over.";
        attribute 'notes' : 'String' = "ADR-EMG-086, architecture.interface_without_data, one diagnostic at authoredArchitecture.interfaces[i] naming the interface and the fix. A local software interface has data when a flow step names it in interfaceRef and lists a data object in its dataRefs, dataIn or dataOut; the flow dataRefs, relationships, schemaRef and names do not count, an unused interface is asked, and a composed alias::IF-* interface is checked in its own model. The tier policy row is WWWEE, as for REQ-EMG-207.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-209";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-209' {
        attribute 'text' : 'String' = "While project tier is at least product, when health scan is requested, the code health check shall report one error for each file below the floor that no baseline entry covers.";
        attribute 'notes' : 'String' = "ADR-EMG-087, health.file_below_floor, one diagnostic per file in the health report with the path, no function. The floor is the file score 10.0 (health.floor of the manifest may lower it, and a lower floor is reported by enghealth check as health.policy_weakened). A file is below the floor when its score, after the waivers, is below it; every source file counts, tests included. A file is covered when the baseline holds an entry (path, function, code) that names a finding of it that the scan found, whatever the value against the recorded one; a stale entry covers nothing, and a file whose every finding is waived scores 10.0. So a new file, or a file with no entry, has to be clean at once, and with an empty baseline every file has to score 10.0. The tier policy row is WWWEE (WWEEE with the safety bundle): a warning at poc, prototype and mvp, an error at product and operational, a warning without a tier, and no POA&M item defers it, like health.regression. The report carries the floor and summary.belowFloor and summary.floorCovered, the files the baseline still covers: the burn-down.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-210";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-210' {
        attribute 'text' : 'String' = "While project tier is at least product, when health check is requested, the code health check shall report one error for each changed file below the floor that no baseline entry covers.";
        attribute 'notes' : 'String' = "ADR-EMG-087. enghealth check evaluates health.file_below_floor for the source files changed between the base revision and the head, with the same floor, level and cover as the scan: it reads the baseline of the head manifest for this only (a regression is still never baselined). A file that gets below the floor, a file that is new below it and a changed file that was already below it and is not covered fail the check where the code is an error; the files are listed under belowFloor of the JSON report and as results of the SARIF rule health.file_below_floor. A lowered floor against the base revision is a weakening (health.policy_weakened, aspect floor). A new or worsened warn finding is no regression, so the floor is the gate that holds a changed file to 10.0 at once.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-211";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-211' {
        attribute 'text' : 'String' = "The engineering model go shall score 10.0 in the code health scan at tier operational for every source file of this repository.";
        attribute 'notes' : 'String' = "ADR-EMG-087, ADR-EMG-088. A requirement of this repository, not of the engine contract, so it is not published. It is met: model/health-baseline.json has no entry (the owner: \"get a 10/10 score in all files in model, tool, flow\"), and the scan of this repository at tier operational reports no finding, no waived finding, no file below the floor and no file a baseline covers. It is verified by TestEveryRepositoryFileScoresTen (cmd/enghealth), which reads the score of every file of the report, tests included, and fails for a file below 10.0, for a diagnostic, a finding, a waiver or a covered file, and for a baseline entry; the floor itself is held at 10.0 by the tests of REQ-EMG-209 and REQ-EMG-210. REQ-EMG-209 and REQ-EMG-210 are the rule that reports a file below the floor; this requirement is the target the owner set for the repository itself.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-212";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-212' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall load each document from every file that its documents entry lists as one document.";
        attribute 'notes' : 'String' = "ADR-EMG-212 (owner request F16: split the model files by unit, loaded as one document). documents.<kind> of engmod.yml is a list of paths or globs relative to the manifest directory (* ? [ ] within one path segment; no **, not absolute, not leaving the directory); a document in one file is a list of one path, the only shape, and a manifest that writes one path is refused with the fix \"write <kind>: [<path>]\". The files are read in list order, sorted within one glob; a file belongs to one document, and an entry that matches no file is an error. Every file declares schemaVersion; the top-level mappings of the files merge key by key and their lists concatenate; the merged document is validated against the CUE schema once, each file keeping its own positions, and decoded strictly. Bundle.Sources records the files of each document and the file and line of each stable ID, key and list item; the Bundle path fields of the documents are gone.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-213";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-213' {
        attribute 'text' : 'String' = "If split document files conflict, then the engineering model go shall reject the model with an error that names the file and line of both definitions.";
        attribute 'notes' : 'String' = "ADR-EMG-212. A conflict is an id that a second file of the document defines in a list the files share (nested lists such as architecture.functionalUnits included), or a key whose value is not a mapping or a list in both files (lintRun.mode, a mapping in one file and a list in another). schemaVersion is the one key every file sets. Within one file a duplicate id is model.duplicate_id of the validator as before. The error is file:line:column of the second definition, the document kind and path, and file:line:column of the first.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-214";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-214' {
        attribute 'text' : 'String' = "The engineering model go shall name in each diagnostic of a document split over files the file that writes the reported element.";
        attribute 'notes' : 'String' = "ADR-EMG-212. A CUE schema error carries the file, line and column of the file that holds the field. model.diagnose of the MCP server takes a file path as its document (the kind of a split document names no single file and is refused with its files), counts as its own only the diagnostics whose element that file writes (by stable ID or by the YAML path of the merged document, DocumentSource.Locate) and gives them their line in that file; requirement link diagnostics name the link file that defines the link. The authoring contract (engineering-model.authoring.v9) lists the files of each document instead of one path.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-215";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-215' {
        attribute 'text' : 'String' = "The engineering model go shall write each edited entity of a split document to the file that defines it and each new entity to the file that the change names, or else to the file of its owning unit.";
        attribute 'notes' : 'String' = "ADR-EMG-212. Edits go to the file that defines the stable ID (DocumentSources.EntityFile): model.patch of the MCP server with the document kind, engchange (a requirements delta updates and removes in the defining files and writes every changed file or none), engws review-links --accept and engws bump (each link in its own file). A new entity goes into the file the change names (file: of a requirements delta, the file path as document of a tool); else into the first file, in load order, that defines an entity of its owning unit (the first appliesTo of a requirement; the owning unit of the parent requirement of a link), and a document of one file takes it in that file. A split document with no entity of the unit, or a new entity without a unit, is an error that asks for the file: the tool never guesses where a new unit goes. The requirements change lock is .requirements.engchange.lock in the model root.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-216";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-216' {
        attribute 'text' : 'String' = "The engineering model go shall read the documents of a model committed at a git revision from the files of that revision.";
        attribute 'notes' : 'String' = "ADR-EMG-212. LoadBundleAtRef, WriteModelAtRef (contract-diff, release-check, model-diff, normalize --ref) and the policy of a base revision that enghealth check compares match the documents entries against the files of the tree at the revision (git ls-tree), never the working tree. A revision committed before documents entries were lists names one path per document; DocumentListManifest reads it as a list of that path, only for a revision that is read (the loader refuses that shape in a model being worked on), as the retired state vocabulary is stripped only there (ADR-EMG-077).";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-217";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-217' {
        attribute 'text' : 'String' = "The engineering model go shall report whether two models hold the same content whatever files their documents are split over.";
        attribute 'notes' : 'String' = "ADR-EMG-212, the equivalence acceptance of the workflow study (normalize(monolithic) == normalize(sharded)). CanonicalModel is the manifest without its documents entry and every document merged from its files as plain data (no comments, quoting or key order), schemaVersion dropped, and every list reached through mappings whose items all carry an id sorted by id; the order of steps and transitions inside an item is kept. engws normalize prints it; --ref REF compares it with the model as committed at REF (the revision before a split) and --against with the model of another manifest, exit 1 with the unified diff when they differ; --merged-out writes the merged model, engmod.yml naming model/<kind>.yml, into another directory (WriteMergedModel). A split by unit command is not provided: an author or agent moves items between files and normalize --ref proves the move.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-218";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-218' {
        attribute 'text' : 'String' = "If model declares a removed field, then the engineering model go shall reject the field with the schema error at its file and line.";
        attribute 'notes' : 'String' = "ADR-EMG-218, which supersedes the decode-only fields of ADR-EMG-075 and ADR-EMG-078 and the precise message of the retired state vocabulary (ADR-EMG-038): no backwards compatibility (owner decision, 2026-11-27). pinned.fingerprint, contract provides and requires ref, composition.allocations (and the Allocation type), behavior.states and the transitions_to and triggered_by relationship types are not in the schema or the Go types, so a model that still writes them fails the load with the field not allowed error of any unknown field, at the file and line. The codes model.pinned_fingerprint_removed, model.provides_ref_removed and model.allocations_removed and their remedies are gone, and an authored mapping of a retired type is model.unknown_mapping_type like any other unknown type. StripLegacyStateVocabulary stays for the models committed at a git revision (REQ-EMG-216).";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-220";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-220' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each finding of a rule in rollout at the lower of the rule maturity and the severity of the project tier.";
        attribute 'notes' : 'String' = "ADR-EMG-095. Each rule has a maturity: off, warn, enforce-new or enforce; a rule that the rollout table (RuleRollouts(), engineRollouts in internal/validate/rollout.go, plus the rules a wrapper passes to ApplyTierPolicyWith) does not list is enforced. ApplyTierPolicy computes the tier result first (the row of a tier-keyed code, the POA&M defer, lifecycle.raise) and then applies the maturity, so the effective severity is the lower of the two: off reports nothing; warn makes an error a warning and keeps a deferred row deferred, unless lifecycle.raise names the code (a project opts in early); enforce-new keeps the tier result and changes the deferred set of the rule (REQ-EMG-221); enforce changes nothing. A finding of a rule at warn or enforce-new carries maturity and its stable location (REQ-EMG-222). The policy stays idempotent and keeps working without lifecycle, where only the maturity applies.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-221";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-221' {
        attribute 'text' : 'String' = "While a rule is at maturity enforce-new, when model check is requested, the engineering model go shall report a finding of the rule as an error only when no exact POA&M defers entry names the finding.";
        attribute 'notes' : 'String' = "ADR-EMG-095. The deferred set of a rule at enforce-new is its exact defers entries: an entry of an honoured POA&M item (open, milestone tier:<project tier>, dueDate not before the date of the run) with the exact code of the finding and a path or ref that names its location (REQ-EMG-222). Such an entry defers the finding to a warning with deferred true and poamRef, even when the rule is untiered and so an error at every tier; a family pattern or an entry without a location defers none of it, an overdue item defers nothing, and an enforced untiered error is never deferred. A core or non-deferrable code is never at enforce-new (REQ-EMG-225). An uncovered error names in its remedy, after the rule's own remedy, the entry {code, path: <location>} that would defer it and that growing the deferred set needs a health.policyDecision.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-222";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-222' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall match each POA&M defers entry by its exact code to the stable location of each finding.";
        attribute 'notes' : 'String' = "ADR-EMG-095. The stable location of a diagnostic path is the path with every list position that the documents resolve replaced by the ID of the item there and a trailing :line or :line:column removed (requirements[3].status is requirements[REQ-A].status, internal/a.go:12 is internal/a.go); a step that does not resolve, and the rest after it, is kept as written. A defers entry names findings, never a rule: its exact code and its path (the path as written or its stable location) or its ref, the ID of any item on the stable location (a requirement, a unit, an interface or another entity the finding is at or below); before, ref named only a requirement, and a code pattern (family.*) or an entry without a location named every finding of the codes. Such an entry names no finding once lifecycle.poam_defers_pattern is enforced (REQ-EMG-246, staged at warn in v0.13): no backwards compatibility (owner decision, 2026-11-27) and no wildcard (the coordinator). The same matching decides whether an entry is unused (REQ-EMG-223). The location is the key that replaces a fingerprint: it does not move when an item is inserted above the finding or a line above it changes, and it is readable in review.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-223";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-223' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report an error at every tier for each POA&M defers entry that names no finding and for each overdue POA&M item that defers findings.";
        attribute 'notes' : 'String' = "ADR-EMG-095. The POA&M defers are the one baseline of accepted existing findings, so the set can only shrink and an entry has an expiry. lifecycle.poam_defers_unused (an entry of an honoured item that matches no diagnostic; an entry with a code pattern or without a path and ref is lifecycle.poam_defers_pattern instead, REQ-EMG-246) was a warning below operational and is an error at every tier; lifecycle.poam_overdue is an error at every tier for an item with defers (an expired entry) and keeps its rows for an item without (an error from product, a warning below). Both stay non-deferrable. Bundle judges the entries of lifecycle.* codes, which it alone emits; engws check judges every entry against its merged list, the complete list of the check (validation, lint, composition, code scan, trace), with UnusedDefers, which the root package exports for the check tool of engineering-flow. Growing the set (an entry that names a finding the base did not defer, a later dueDate, a changed milestone, a reopened item) is health.policy_weakened in enghealth check against the base revision (REQ-EMG-155). The entries of an item are compared as sets of findings, never as written: DeferCovers of internal/validate tells whether an entry names every finding another can name, by the matching that defers a finding (REQ-EMG-222) at the documents of the head bundle, and an entry of the head is new only when no entry of the same item at the base covers it, so narrowing an entry (a file to a line of it, a ref to a path below it), naming the same finding by its position instead of its stable location and removing an entry are no weakening; an entry that names a rule (a code pattern or no location) is covered only by the same entry. The message counts entry(ies). A defers path names a file or a stable location, never a folder prefix (REQ-EMG-222), so a base entry whose path is a folder of new entries of the same code named no finding: replacing it by entries for its files is a weakening, and the message adds that the base entry names no finding.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-224";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-224' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each open POA&M item that defers findings without a due date or a reason.";
        attribute 'notes' : 'String' = "ADR-EMG-095. The baseline is hard: every deferred finding has an expiry and a reason. lifecycle.poam_defers_undated at authoredArchitecture.poamItems[i].dueDate: an item whose defers never expire would be a baseline without expiry. lifecycle.poam_defers_unreasoned at authoredArchitecture.poamItems[i].reason: the new field reason of a POA&M item says why its deferred findings are accepted until the due date (riskRef names the accepted risk, which many items share; the reason is the item's own). A completed item defers nothing and is not asked. Both rules are new and fire on existing models, so they are rows of the engine rollout table: warn since v0.13, a warning at every tier, kept at warn through v0.14 (ADR-EMG-261), and an error at every tier from v0.15 (warn to enforce, because a gate code is never deferred; listed in testdata/enforced-codes.txt). Both are non-deferrable gate codes.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-225";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-225' {
        attribute 'text' : 'String' = "The engineering model go shall hold each new rule of its own at maturity warn for one minor release.";
        attribute 'notes' : 'String' = "ADR-EMG-095; the convention is the doc comment of engineRollouts in internal/validate/rollout.go. A requirement of this repository, not of the engine contract, so it is not published. The release convention: a new rule that can fire on an existing model enters engineRollouts at warn with since the next minor release; the release after promotes it to enforce-new, or to enforce for a core or gate code; a later release enforces it, removes it from the table and adds it to internal/validate/testdata/enforced-codes.txt. A rule that fires only on a field a model opts into needs no rollout (optInCodes). TestEngineRolloutsFollowTheReleaseConvention holds every row to off, warn or enforce-new, a since of the latest release in CHANGELOG.md or the next minor and no core or gate code at enforce-new; TestEveryNewRuleStartsInRollout holds every diagnostic code literal of the source to an enforced code, a rollout row or an opt-in code.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-230";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-230' {
        attribute 'text' : 'String' = "The engineering model go shall accept an acceptance record with actor, date, statement, decision reference, role, revision and independence on every decision, risk and threat scenario.";
        attribute 'notes' : 'String' = "ADR-EMG-230. One record type, model.AcceptanceRecord (CUE #AcceptanceRecord in common.cue), is the acceptedBy of a decision (new), a risk and a threat scenario. actor is the person who accepted: an ACT-* actor of the model, an @login or a name, never an AI model or agent (REQ-EMG-233), except the acceptance of a decision by an AI agent that the AI decides option allows (REQ-EMG-301, REQ-EMG-303). role is the RAPID or life-cycle role the acceptance was given in (free text, for example decide or owner) and revision the full git commit or tree SHA it applies to; both are optional, revision is required by REQ-EMG-234. independence is required (REQ-EMG-231, REQ-EMG-238) and is author or other-person (REQ-EMG-239), or same-model or other-model in the acceptance of a decision by an AI agent under the AI decides option (REQ-EMG-301). The authoring contract lists decision acceptedBy as an object of acceptanceRecord, risk acceptsFindings as list<string>, the role, revision and independence fields and the enum acceptanceRecord.independence. MCP model.entity (REQ-EMG-235) and the AsciiDoc documents (REQ-EMG-236) show the record. The owner approved approval records tied to a revision (owner decision, 2026-11-27).";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-231";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-231' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each acceptance record without a valid independence or with a revision that is no full git object name.";
        attribute 'notes' : 'String' = "ADR-EMG-230, ADR-EMG-238. independence says how far the accepting person is from the author of what they accept: author (the accepting person wrote it) or other-person (a person other than its author accepts it). same-model and other-model, the review values of an approval line, describe a check by an AI model and are no acceptance (REQ-EMG-239), except in the acceptance of a decision by an AI agent under the AI decides option (REQ-EMG-301). It is required: a record without it is incomplete, so an accepted risk or threat scenario is acceptance.independence_missing (REQ-EMG-238, in rollout) and an accepted DEC-TIER-* or DEC-INFO-CLASS decision decision.acceptance_unrecorded (REQ-EMG-232). Another value, and a revision that is not 40 or 64 lowercase hexadecimal digits (an abbreviated SHA can become ambiguous and a policy compares it exactly), is model.invalid_acceptance (error) at the field; AcceptanceRefs.Resolves is false for such a record, so the Gemara policy does not list the risk as accepted.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-232";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-232' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each accepted tier or information class decision that lacks a complete acceptance record.";
        attribute 'notes' : 'String' = "ADR-EMG-230. decision.acceptance_unrecorded (an error, in rollout at warn since v0.13; amended on 2026-11-30: emitted at the severity of the rule and capped by the rollout table, like acceptance.independence_missing, so its promotion needs only the table, REQ-EMG-249) at decisions[i].acceptedBy of a decision with status accepted whose ID is DEC-TIER-* or DEC-INFO-CLASS (or DEC-INFO-CLASS-*) and whose acceptedBy is missing or lacks actor, date, statement or decisionRef, or independence; the message names the missing parts and says the actor is a person. Other decisions are not asked, but the fields of any decision acceptedBy are checked as for risks (model.invalid_acceptance, acceptance.actor_not_person). It was a warning in v0.13 and v0.14 (at warn in the rollout table, ADR-EMG-095, extended by ADR-EMG-261) was at enforce-new in v0.15 and is enforced from v0.16: an error at every tier that no POA&M defers entry defers. A consumer that creates a project may record the tier decision with the acceptance of the person who answered the tier question (their @login, the date and their words); the engine checks the record, it does not write it, and no tool may write it for the person (REQ-EMG-242).";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-233";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-233' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall reject each acceptance record whose actor is not a person except as REQ-EMG-301 allows.";
        attribute 'notes' : 'String' = "ADR-EMG-230. acceptance.actor_not_person (error, rank-0 core code, never deferred) at acceptedBy.actor of a decision, a risk or a threat scenario when the actor is an AI model id (a word claude, opus, sonnet, haiku, gpt or gpt*, chatgpt, codex, copilot, gemini, llama, mistral, deepseek or grok, case-insensitive), a provider/model form (anthropic/claude-opus, openai/o3; an @org/team handle is not one), a bot account (*[bot]), a registered engineering-flow agent name or an ACT-* actor ID with the word AI, LLM, AGENT or BOT. An ACT-* actor of the model, an @login and a name pass (Ai Tanaka and Claudette Ng are people). An agent never accepts on the owner's behalf: a model id goes in a review, never in an acceptance. An actor in a form other than ACT-* is not looked up in the actors of the model. The one exception is the AI decides option (ADR-EMG-301): the acceptance of a decision, never of a risk or a threat scenario, by an AI agent with role ai-decides counts while the option is on (REQ-EMG-301) and, with an explicit AI decides: no line in the tier decision, when dated on or before its acceptance (REQ-EMG-303); a project whose tier decision never had the line gets the error for every such acceptance. Narrowed on 2026-12-11 to name the exception; the narrowed text awaits the owner's approval.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-234";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-234' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each accepted risk that accepts blocking findings without the revision it accepts them for.";
        attribute 'notes' : 'String' = "ADR-EMG-230. The owner takes the risk decisions on blocking findings, such as a missing review (owner decision, 2026-11-27). A risk lists in acceptsFindings the blocking findings it accepts, by code (an engine diagnostic code or an engineering-flow policy code such as a missing human review or a pull request over its size limit); its acceptedBy.revision is then required, because the acceptance holds for that one revision only. acceptsFindings is a record written after the fact: the owner accepted the block where it was raised (for example in the pull request), revision is the head they accepted and the review of the change that adds the record is the evidence. It is not an input that a gate reads to clear a block on the revision it evaluates, which cannot name itself (ADR-EMG-238). An accepted risk with acceptsFindings and no revision is risk.acceptance_unrecorded naming revision (error). The engine does not check the codes: they belong to the policy that reads them. The existing risk acceptance (status accepted or response accept, complete acceptedBy, owner) covered who and when but not which block nor which revision; acceptsFindings and revision are the smallest addition.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-235";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-235' {
        attribute 'text' : 'String' = "While mcp server is enabled, when mcp tool call is received, the engineering model go shall return each decision by ID with its acceptance record.";
        attribute 'notes' : 'String' = "ADR-EMG-230. model.entity finds a decision by its ID after the authored architecture entities (kind decision) and returns it with AcceptedBy; a risk is returned with AcceptsFindings and the role, revision and independence of its record. A decision without acceptedBy is returned without the field (json omitempty), as are empty acceptsFindings, role, revision and independence.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-236";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-236' {
        attribute 'text' : 'String' = "When generation run is requested, the engineering model go shall publish each authored acceptance record in the AsciiDoc architecture publication output.";
        attribute 'notes' : 'String' = "ADR-EMG-230. The decision records document gives a decision with acceptedBy an Accepted by entry (actor, then the date, role, independence, revision and decision that are set) and an Acceptance statement entry after its Date; a decision without one renders as before. The architecture document gives, after the Gemara risks, a Risk Acceptance table of each risk with acceptedBy: the risk, the record on one line, the statement and the findings it accepts; without any record there is no table.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-237";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-237' {
        attribute 'text' : 'String' = "The engineering model go shall provide no compatibility path for a removed model form.";
        attribute 'notes' : 'String' = "ADR-EMG-230. No backwards compatibility (owner decision, 2026-11-27). A compatibility path is a name, a warning or a code path kept only for a removed form. Removed with this requirement: the State alias of MachineState in internal/model and in the root package (behavior.states was removed in v0.11.0, ADR-EMG-038; use MachineState), the engws bump warning for a consumer whose check pins an engine below v0.10.0 (every supported engine reads lifecycle; engine.pin_outdated already asks for the current pin) and the comments that still described a deprecated contract ref as read for one release. The loader rejections of removed fields (load.go, removed_fields.go) stay: they are errors that name the new form, not compatibility.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-238";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-238' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each accepted risk or threat scenario whose acceptance record has no independence.";
        attribute 'notes' : 'String' = "ADR-EMG-230, ADR-EMG-095, ADR-EMG-238. acceptance.independence_missing (an error, in rollout at warn in v0.13 and v0.14, ADR-EMG-261, at enforce-new in v0.15 and enforced from v0.16) at acceptedBy.independence of a risk with status accepted or response accept, or a threat scenario with status accepted, whose acceptedBy is set and has no independence. It replaces the tightening of risk.acceptance_unrecorded: that code is rank 0 (an error at every tier that no POA&M item defers), so asking it for independence would have turned every accepted risk of an existing model red at the engine bump, against the release convention of ADR-EMG-095 (a new rule that can fire on an existing model ships at warn for one minor release). The owner approved the staged rollout; it is rollout, not compatibility (no backwards compatibility, owner decision, 2026-11-27). risk.acceptance_unrecorded keeps actor, date, statement or decisionRef, and revision for acceptsFindings. A record without independence does not resolve (REQ-EMG-241), so the Gemara policy and the accepted scopes do not count it meanwhile. decision.acceptance_unrecorded keeps independence among its missing parts (it is at warn itself).";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-239";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-239' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall reject each acceptance record whose independence is not the independence of a person except as REQ-EMG-301 allows.";
        attribute 'notes' : 'String' = "ADR-EMG-238. An acceptance is a person's, so acceptedBy.independence is author (the accepting person wrote what they accept) or other-person (a person other than its author accepts it). same-model and other-model are values of a review line: they describe a check by an AI model and are model.invalid_acceptance at acceptedBy.independence, with a message that says so, at every tier (rank 0, model.invalid_*). The field is new in v0.13, so no released model writes it and the check needs no rollout. model.Independences and the authoring contract enum acceptanceRecord.independence are author and other-person. The exception is the AI decides option (ADR-EMG-301): the acceptance of a decision by an AI agent that REQ-EMG-301 or REQ-EMG-303 counts takes same-model or other-model, and author or other-person there is model.invalid_acceptance (REQ-EMG-302). Narrowed on 2026-12-11 to name the exception; the narrowed text awaits the owner's approval.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-240";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-240' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall reject each acceptance record whose actor is an actor of kind agent or system except as REQ-EMG-301 allows.";
        attribute 'notes' : 'String' = "ADR-EMG-238, extends REQ-EMG-233. An architecture actor takes an optional kind: person (a person or a role people hold), agent (an AI model, agent or bot) or system (a pipeline, service or other automation). acceptance.actor_not_person is reported for an ACT-* actor of kind agent or system and for an ACT-* actor whose name names an agent or automation (AI Agent, CI Pipeline); a kind of person cannot clear an ID or a name that names an agent. ActorNotPerson also strips @ before the lookup of the engineering-flow agent names (@ef-implementer), names an @login or ACT-* ID with the word bot, agent, ai, llm, assistant, automation or pipeline (@ci-bot, @deploy-agent), the model and assistant names qwen, cursor, windsurf, aider and openhands, and the o-series ids o1 to o9; devin, kimi and assistant, which are also people's names or common words, name a model only in a compound written without spaces (devin-ai, kimi-k2), never as a name (Devin Miller) or a plain login (@devin). Homoglyphs are not normalised (no Unicode normalisation dependency); an impersonating spelling stays the reviewer's finding. The exception is the AI decides option (ADR-EMG-301): the acceptance of a decision by an actor of kind agent counts as REQ-EMG-301 and REQ-EMG-303 allow; an actor of kind system and a bot account never count. Narrowed on 2026-12-11 to name the exception; the narrowed text awaits the owner's approval.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-241";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-241' {
        attribute 'text' : 'String' = "The engineering model go shall count a risk as accepted only when its owner accepted it with a complete acceptance record that resolves.";
        attribute 'notes' : 'String' = "ADR-EMG-238. AcceptanceRefs.Resolves takes the risk: its acceptedBy is complete (independence included), every field resolves and the actor is a person (REQ-EMG-240); a risk with acceptsFindings has a revision; a risk with an owner was accepted by that owner (the actor is the owner); and a decisionRef counts only when that decision has its own acceptedBy that resolves the same way, followed through further decisionRefs, a cycle resolving nothing. The Gemara policy (risks.accepted), the accepted scopes and the accepted dependencies of the tier policy (AcceptedRiskScopes, AcceptedRiskDependencies) read it, so they count no acceptance validation would not. risk.acceptance_not_owner stays a warning: a risk accepted by another actor is reported but does not count.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-242";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-242' {
        attribute 'text' : 'String' = "While mcp server is enabled, when mcp tool call is received, the engineering model go shall refuse each model entity edit that records an acceptance.";
        attribute 'notes' : 'String' = "ADR-EMG-238. A person records an acceptance; a tool never writes one for them. model.patch refuses, as a tool error and also as a dry run, a set, append or remove under acceptedBy (a nested field or the whole record, at any segment of the field path), a value that carries an acceptedBy key at any depth, and setting a status field to accepted or a response field to accept (compared trimmed and case-insensitively) at any depth of the field path or of a value, on any entity (amended on 2026-11-30: the loaded model may predate the document on disk, so the kind of an entity is not asked). model.patch cannot create an entity: it edits fields below an existing list item, and no entity type holds risks, threat scenarios or decisions; an item appended there with a new ID is no entity and fails validation, so it is not written. unset of acceptedBy is allowed: it withdraws a claim. The README example that set acceptedBy.statement is removed, and the tool description no longer suggests it.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-243";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-243' {
        attribute 'text' : 'String' = "Where system composition is enabled, when generation run is requested, the engineering model go shall read each dependency manifest that names one path per document as a list of that path.";
        attribute 'notes' : 'String' = "ADR-EMG-212. A published version is immutable: a dependency released before documents were lists names one path per kind and cannot be republished. The composition loads every published dependency (module cache entry or OCI fetch; amended on 2026-11-30: a workspace replacement is a local checkout and is loaded strictly, REQ-EMG-248) with LoadPublishedCanonicalBundle, which reads the manifest through DocumentListManifest, permanently, like the git revision reads of REQ-EMG-216; the dependency confinement reads it the same way, so a one-path entry is confined like a list entry. The project's own manifest is still refused in that form with the fix (no backwards compatibility, owner decision, 2026-11-27).";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-244";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-244' {
        attribute 'text' : 'String' = "The engineering model go shall run each git call that reads a model at a git revision in a hardened environment.";
        attribute 'notes' : 'String' = "Security review M6 of the integration of 2026-11-27. internal/gitmodel (contract-diff, model-diff, normalize --ref, release-check, LoadBundleAtRef, CheckoutAtRef) gets the hardening of the health git reader (REQ-EMG-156, internal/health/git.go, which gitmodel cannot import by the layering rules): no shell; an environment of PATH, HOME, LANG, LC_ALL and TMPDIR (and SYSTEMROOT, COMSPEC, TEMP, TMP on Windows) with GIT_OPTIONAL_LOCKS=0, GIT_CONFIG_GLOBAL=/dev/null and GIT_CONFIG_NOSYSTEM=1, so no token or GIT_* override of the caller and no user or system configuration reaches git; -c core.hooksPath=/dev/null, core.fsmonitor=false and log.showsignature=false on every call; a 30 second bound for a call that returns output and 5 minutes for git archive; stdout bounded at 64 MiB and the stderr kept for a message at 64 KiB.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-245";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-245' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall refuse each document file that resolves outside the model root.";
        attribute 'notes' : 'String' = "Security review M7 of the integration of 2026-11-27. DirMatcher, which matches the documents entries against the files below the manifest directory, resolves the symlinks of each match and refuses a file that resolves outside that directory (ErrDocumentOutsideModel, resolves outside the model root), as model.patch already refuses to write one (REQ-EMG-113). A pattern that leaves the directory lexically was already refused (REQ-EMG-212); a symlink to a file inside the model loads. The composition reports such a dependency file as composition.dependency_path_escape (REQ-EMG-049). Amended on 2026-11-30: a match that cannot be read (Stat fails other than with not exist, for example permission denied) is an error of DirMatcher, never a file left out, and the dependency confinement reports a documents entry it cannot check as composition.dependency_path_escape (cannot be checked) and does not load the dependency: the check fails closed.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-246";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-246' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall defer findings by a POA&M defers entry that names a code pattern or no location only while its rule is in rollout at warn.";
        attribute 'notes' : 'String' = "ADR-EMG-095, amending ADR-EMG-033 (architecture review N5 of the integration of 2026-11-27). A defers entry with a code pattern (family.*) or without a path and ref names a rule, not findings: lifecycle.poam_defers_pattern at authoredArchitecture.poamItems[i].defers[j], a gate code (non-deferrable), in the rollout table at warn in v0.13 and v0.14 (ADR-EMG-261) and enforced from v0.15 (listed in testdata/enforced-codes.txt). While it is at warn (or off) and lifecycle.raise does not name it, such an entry defers what ADR-EMG-033 let it defer: the pattern matched as a code prefix (an entry without a location matches its code everywhere), the path and ref as for an exact entry, tier-keyed codes and warnings only, never a core or gate code and never a finding of a rule at enforce-new, whose deferred set is its exact entries. Enforced (or raised), it defers nothing and is an error at every tier. It is not also lifecycle.poam_defers_unused. Staging is rollout, not compatibility: the old form ends at v0.15. engineering-flow tier.mjs debt has to write one located entry per finding before its pin reaches v0.15.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-247";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-247' {
        attribute 'text' : 'String' = "The engineering model go shall copy only committed blobs outside git directory segments from a git revision.";
        attribute 'notes' : 'String' = "Security review N5 and quality review of the integration of 2026-11-27. internal/gitmodel reads engmod.yml and every document file at a revision with git cat-file blob, as the health git reader does (REQ-EMG-156), so no textconv driver or other conversion of the repository runs on what the loader reads. CheckoutAtRef skips each git archive entry with a path segment that git or the file system reads as .git: compared case-insensitively and without the trailing dots and spaces Windows drops (.GIT, .git., .git with a space), so a crafted tree cannot hand the next git call in the checkout a configuration, hooks or objects; .gitignore, a.git and .github are written. git archive still applies the export attributes of the tree; a smudge filter needs a driver in the repository configuration, which the hardened git of REQ-EMG-244 does not take from the user or the system.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-248";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-248' {
        attribute 'text' : 'String' = "Where system composition is enabled, when generation run is requested, the engineering model go shall read the manifest of each dependency that a workspace replacement provides like the project manifest.";
        attribute 'notes' : 'String' = "ADR-EMG-212 (amended on 2026-11-30), quality review of the integration of 2026-11-27. A workspace replacement (engmod.work.yml) names a local checkout of a dependency under development, not a published version, so the published-form reading of REQ-EMG-243 does not apply: the composition loads it with LoadCanonicalBundle, and a manifest there that names one path per document fails the composition with composition.load_failed and the fix write <kind>: [<path>]. The confinement (REQ-EMG-049, REQ-EMG-245) still reads every dependency manifest in both forms before the load. A sibling checkout (workspace users) was already loaded strictly.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-249";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-249' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each finding of an engine rule in rollout at the maturity of the rule in every validation result.";
        attribute 'notes' : 'String' = "ADR-EMG-095 (amended on 2026-11-30), quality review of the integration of 2026-11-27. validate.Bundle applies the maturity of the engine rollout table to its own diagnostics before it returns them: a rule that is off reports nothing, an error of a rule at warn is a warning with maturity warn unless lifecycle.raise names the code, and a finding of a rule at enforce-new carries its maturity, location and remedy; since v0.15 (the first rules at enforce-new) a finding of a rule at enforce-new that an exact defers entry of an open POA&M item of the project tier defers is a deferred warning naming the item, as in ApplyTierPolicy, unless lifecycle.raise names the code. The exporters and generators that gate on Bundle without the tier policy (NAF, SysML, OSCAL, Structurizr, Threat Dragon, the view generator, the requirements delta, the link review) therefore never fail on a rule at warn; ApplyTierPolicy applies the same maturity again, which changes nothing. Each rule is emitted at its own severity (lifecycle.poam_defers_undated, lifecycle.poam_defers_unreasoned, lifecycle.poam_defers_pattern, acceptance.independence_missing and decision.acceptance_unrecorded are errors), so its promotion is a change of the table only.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-250";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-250' {
        attribute 'text' : 'String' = "When workspace staging is requested, the engineering model go shall stage a checkout of its own repository as a CUE module with source kind git.";
        attribute 'notes' : 'String' = "End-to-end finding of 2026-12-01 (v0.14.0). engws stage refuses a checkout whose cue.mod/module.cue has no source field, as cue mod publish does (REQ-EMG-080), and the engine's own module file had none, so a workspace with a checkout of the engine could not be staged. The repository's cue.mod/module.cue declares source: kind: \"git\"; the README module example shows the field. The engine writes no module file for a project (no init template); the test fixtures that are never staged keep theirs as they are.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-251";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-251' {
        attribute 'text' : 'String' = "When workspace sync is requested, the engineering model go shall name each checkout that it counts as published without a registry check in one line with the fix.";
        attribute 'notes' : 'String' = "End-to-end finding of 2026-12-01 (v0.14.0). A clean checkout at tag v<module.version> whose publication the registry cannot answer (CUE_REGISTRY unset, a route to none, a failing registry) still counts as published, so an offline developer is not forced into local mode (REQ-EMG-068), and sync left it out of engmod.work.yml with only \"0 local\" and the registry note. Plan.Unchecked returns those checkouts, and engws status and engws sync (and pin and unpin, which sync) print one note: publication not checked, assumed published and not local, each checkout with its module path and tag, then run engws sync --all to use the local checkouts (engws pin <repo> for one), or set CUE_REGISTRY to a registry engws can reach. A local checkout (changed, pinned or --all) is never named, and with --all or a registry that answers there is no such line. The README section on engmod.work.yml names sync --all, pin and unpin.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-252";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-252' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall classify as verification code all Kani proof code including harnesses, contract harnesses and items compiled only for Kani.";
        attribute 'notes' : 'String' = "ADR-EMG-252. The code scanner (internal/codemap/kani.go) marks a function with #[kani::proof] or #[kani::proof_for_contract(f)], also written as #[cfg_attr(kani, kani::proof)], as a test entry point of kind proof (Symbol.IsTest and Symbol.Proof), and every item under #[cfg(kani)] or cfg(all(kani, ..)) on it or an enclosing item, or in a file or module with #![cfg(kani)], as test-only code: a helper there needs no TRLC-LINKS and a link on it is verification.helper_link. A production function keeps #[kani::requires], #[kani::ensures] and #[kani::modifies] (also through cfg_attr(kani, ..)) as its contracts (Symbol.Contracts, Declaration.Contracts) and stays production code. Code health counts a harness and a #![cfg(kani)] file as test code. KaniFactsOf reads the facts the proof rules use: each harness with its kind, contract target, unwind bound, assertions, covers, loops, calls and stubs, and every other function with unsafe, loops, calls, contracts and test-only.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-253";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-253' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each requirement that a Kani harness links with its proof-linked state, its harness results and a proved state that only a current passing recorded run that is not vacuous sets.";
        attribute 'notes' : 'String' = "ADR-EMG-252. The verification inference makes one check of Kind proof and Method analysis per Rust file whose harnesses link requirements (VerificationCheck.Proofs, ID VER-INF-PROOF-*), separate from the test check of the file. A trace row lists each linking harness in proofs (harness path, file, line, kind, crate, the result pass, failed, vacuous, stale or unrecorded with its reason, and the verdict, check counts, covers and unwind bound of the recorded run), sets proofLinked, and sets proved and adds analysis to evidenceMethods only for a harness with a current passing run that is not vacuous (a successful run of a harness that states no property, or with vacuous checks, has the result vacuous and is no evidence). The summary counts proofLinked and proved (omitted when zero). A dependency requirement verified only by harnesses has the delegated status proof-linked. MCP trace.matrix returns the row fields and the counts; tests.forRequirement returns the linked harnesses in proofs, apart from the tests. The facade exposes TraceProofRef and TraceProofCovers.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-254";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-254' {
        attribute 'text' : 'String' = "When generation run is requested, the engineering model go shall record each harness of one cargo kani run of a crate with its verdict, check counts, covers, unwind bound and the sha256 of the crate sources.";
        attribute 'notes' : 'String' = "ADR-EMG-252. engkani record --model engmod.yml --crate <dir> [--log <file>|-] [--default-unwind N] [--results <path>] parses the regular or terse output of cargo kani (Kani 0.68: Checking harness, the RESULTS check list, the SUMMARY counts, VERIFICATION:- SUCCESSFUL or FAILED, the final Complete line) and writes generated/kani/results.json (schema engmod-kani-results/1): per harness the crate name and directory, the harness path, the file and line where the record finds it, the verdict (successful, failed, or error without a verdict line), checks, failedChecks, unreachableChecks, covers (total, satisfied, unsatisfiable, unreachable), the failed descriptions, the vacuous checks, the unwind bound (the harness attribute, else --default-unwind) and the sha256 of the crate sources (Cargo.toml, Cargo.lock and every .rs file below the crate without target/, dot-directories and nested crates). A second record of the crate replaces its rows. A cut output (the Complete line names more harnesses than it holds) or output without a harness is refused with exit 2; a failed harness is recorded and exits 1. engkani never runs Kani.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-255";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-255' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall warn at each Kani harness with a recorded run that is missing, stale or failed.";
        attribute 'notes' : 'String' = "ADR-EMG-252. The verification inference finds the row of each harness in generated/kani/results.json by crate directory and harness path (a unique name as fallback) and compares its sha256 with the current crate sources. verification.proof_unrecorded: no row, or no readable record. verification.proof_stale: the crate changed since the run, so the row is no evidence. verification.proof_failed: the current run failed; the requirement then also fails like a failing test (verification.failed, which names the harness). All three were at warn in v0.14, were at enforce-new in v0.15 and are enforced from v0.16. The record is unsigned: CI has to run cargo kani and engkani record again and compare.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-256";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-256' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall warn at each requirement with analysis among its verification methods that is realized in Rust and that no Kani harness links.";
        attribute 'notes' : 'String' = "ADR-EMG-252. verification.proof_missing at requirements[i]: the requirement has analysis in verificationMethods, is neither retired nor rejected, Rust production code links it or a unit it applies to owns Rust production code, and no harness links it. A machine invariant that lists it does not count: Quint proves the modeled machine, not the Rust code that realizes the requirement. At warn in v0.14, at enforce-new in v0.15, enforced from v0.16. It replaces the kani.proof_missing of the engineering-flow check tool.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-257";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-257' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall warn at each Kani harness that states no property or whose recorded run shows it vacuous.";
        attribute 'notes' : 'String' = "ADR-EMG-252. verification.proof_vacuous: a #[kani::proof] harness with no assert!, assert_eq!, assert_ne!, debug_assert*, kani::assert or kani::cover! (a proof_for_contract harness checks the contract instead), or a current recorded run with vacuous checks: an unsatisfiable cover, or an unreachable assertion or cover of the harness itself (its assumptions exclude every input). An unreachable check of the code under proof is normal and not reported. At warn in v0.14, at enforce-new in v0.15, enforced from v0.16. Independent of the rollout, a current successful run of such a harness has the result vacuous, not pass, so it never makes its requirement proved.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-258";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-258' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall warn at each Kani harness that runs a loop without a stated unwind bound.";
        attribute 'notes' : 'String' = "ADR-EMG-252. verification.proof_unbounded: the harness body loops, or it reaches by name (transitively, within its crate) a function whose body loops, and it has no #[kani::unwind(N)] and its recorded row no unwind bound (engkani record --default-unwind). The message names the looping function. At warn in v0.14, at enforce-new in v0.15, enforced from v0.16.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-259";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-259' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall warn at each Kani stub that gives no reason why it is sound.";
        attribute 'notes' : 'String' = "ADR-EMG-252. verification.proof_stub_unreasoned at the attribute line: a #[kani::stub(original, replacement)] of a harness without a // comment after it on its line or a // comment line directly above it that is no trace marker. An unsound stub proves the harness for code that never runs. At warn in v0.14, at enforce-new in v0.15, enforced from v0.16.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-260";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-260' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall warn at each function that no proof checks of a crate with harnesses, including unsafe functions and functions with Kani contracts.";
        attribute 'notes' : 'String' = "ADR-EMG-252. verification.proof_unsafe_unproved: a production unsafe fn of a crate that has a harness, which no harness of the crate reaches through calls by name and no #[kani::proof_for_contract] names. verification.proof_contract_unchecked: a production function with kani::requires, ensures or modifies that no proof_for_contract harness names; an unchecked contract is only an assumption for every proof that relies on it. A crate without a harness is not judged (the model cannot mark crates that require proofs; engineering-flow decides that by tier). Both at warn in v0.14, at enforce-new in v0.15, enforced from v0.16.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-261";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-261' {
        attribute 'text' : 'String' = "When workspace sync is requested, the engineering model go shall name the release tag at the HEAD of a checkout whose model version differs from it with the fix.";
        attribute 'notes' : 'String' = "End-to-end finding of the composed check of a family (2026-12-01). A checkout is local when HEAD is not at tag v<module.version>; a checkout whose HEAD carries another release tag (a model version in engmod.yml that lags the release or Go module tag, as the engine's own v0.1.0 does) was only reported as HEAD is not at tag v<module.version>, and a consumer that pins the release tag then composed the published module instead of the checkout without a word why. The untagged reason (engws status, sync, stage) now names the release tags at HEAD (vMAJOR.MINOR.PATCH with an optional suffix) and the fix: set module.version to the released version or tag v<module.version>. Text only: the classification is unchanged.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-262";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-262' {
        attribute 'text' : 'String' = "When go api call is received, the engineering model go shall resolve each CODE reference of a bundle that LoadBundle returns against the files and declarations of the code scope of the model.";
        attribute 'notes' : 'String' = "ADR-EMG-081. A consumer of the Go API (engineering-tool) loads a model with LoadBundle and validates it with ValidateBundle. The root LoadBundle was model.LoadBundle, which attaches no CODE identifier index, so ValidateBundle rejected every CODE-* reference (sourceRefs, mappings, control verifications) that the engine's own check accepts, and the consumer had to call GenerateFromFile(manifest, \"\") to get the engine's verdict. The root LoadBundle now is codescan.LoadBundle: it attaches the lazily built index of the model's code scope (the module root, git-ignored files, inferenceHints.exclude and nested modules left out), as every generator of the engine does. Chosen over exporting WithCodeIndex: one call gives the bundle the engine validates, a consumer cannot forget the second step, no public name is added, and the index is built only when a CODE-* reference is validated. A bundle of LoadBundleAtRef or one built in memory has no index, as before.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-263";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-263' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall load the optional process documents of each module.";
        attribute 'notes' : 'String' = "ADR-EMG-264 (design decision D2, option a). The process documents are the process and the method document; a module of kind process names only the catalog, decisions and process documents. documents.process and documents.method are optional for every module kind and decode into Bundle.Process and Bundle.Method; the CUE manifest schema requires the six system documents (requirements, architecture, behavior, assurance, compliance, views) of every kind but process, and the process document of kind process. A process-only module has no requirement switches: requirementLinks and lintRun.mode are not asked and its requirements schemaVersion is not judged. The authoring contract is engineering-model.authoring.v10 with the PROC, ROLE, ATY, TOOL, MB, STD and PH prefixes.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-264";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-264' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall validate each process document against its CUE schema.";
        attribute 'notes' : 'String' = "ADR-EMG-264. internal/model/schema/process.cue and method.cue are closed definitions: flows PROC-* with a MAJOR.MINOR.PATCH version and an owner, steps with a local ID and kind action, decision, checkpoint, ci-check, subflow or handoff, a performer {role, kind person, agent or ci, level A0 to A4, acceptedBy, reverse}, RAPID role lists, entry and exit criteria with check {kind ci, human or agent, rules, role} and evidence, events with start and end event types only, next, branches, target, lock and standards mappings {clause, relation satisfies, contributes or evidences, evidence, status proposed, confirmed or retired, confirmed {by, on, flowVersion, edition}, note, applies}; roles ROLE-*, tools TOOL-*, artifact types ATY-* with owner, openIn and notLinkable, standards STD-* with edition and clauses in the standard's own ID form, phases PH-*, statements of applicability, and method bindings MB-* with a FLOW/STEP step and coverage handled, partial, model-only, not-handled or out-of-scope. The documents hold definitions only: no run, no measurement, no product identifier.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-265";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-265' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each process step that breaks a step rule of the process documents.";
        attribute 'notes' : 'String' = "ADR-EMG-264, design 6.6. The step rules cover the roles, decision rights, automation level, successors and target of a step. Errors with remedies: process.role_unknown, process.phase_unknown, process.flow_unknown, process.step_unknown (next, branches, a hand-off to FLOW/STEP), process.dependency_undeclared (an alias:: that names no dependency), process.decider_missing and process.decider_multiple (a decision or checkpoint without exactly one rapid.D), process.rapid_not_person (an agent or ci role in rapid.D or rapid.A), process.accepted_by_missing (A2 without acceptedBy), process.reverse_missing (A3 without reverse), process.target_missing (a subflow or hand-off without target) and process.duplicate_id. The rules fire only on the opt-in documents (optInCodes of the rollout convention).";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-266";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-266' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each standards mapping that breaks a mapping rule of the process documents.";
        attribute 'notes' : 'String' = "ADR-EMG-264, design 6.6 and 7. The mapping rules cover the mappings of steps and method bindings and the statements of applicability. process.clause_unknown, process.clause_ambiguous (two standards of the module define the clause; write STD-ID/CLAUSE), process.standard_unknown, process.not_applicable_unreasoned, process.mapping_confirmation_incomplete (status confirmed without confirmed {by, on, flowVersion, edition}), process.mapping_confirmed_by_agent, process.mapping_confirmation_stale (confirmed for another major flow version or another edition) are errors; process.mapping_without_evidence (a satisfies mapping without evidence) is a warning. A mapping without status is proposed.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-267";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-267' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each artifact type that breaks an artifact type rule of the process documents.";
        attribute 'notes' : 'String' = "ADR-EMG-264, design 6.6 and 9. An artifact type names its owner tool and a link template or the reason it cannot be linked. process.artifact_type_unowned, process.artifact_type_unlinkable, process.tool_unknown (an owner or link template tool that is not defined or published) and process.artifact_type_unknown (an input, output or evidence that names no artifact type) are errors.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-268";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-268' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall resolve each process reference to a dependency through the publications that the dependency selects.";
        attribute 'notes' : 'String' = "ADR-EMG-264. A module with process or method documents resolves, as process imports without a subsystem, the dependencies its references name (alias::ROLE-X, alias::PROC-X/STEP, alias::CLAUSE, alias::STD-X/CLAUSE); a module of kind process resolves every dependency it declares. An import is published through the union of its selected publications (manifest publications gain the process and method facets: flows with their steps, roles, tools, artifact types, standards with their clauses and phases; method bindings), resolves its own imports and is locked like a subsystem dependency. The composed pass reports process.reference_unpublished and the unknown codes for references into dependencies, and the rules that need an imported role or flow; the local pass (validate.Bundle) decides only local references. The same module at two versions is process.module_version_conflict in the projection.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-269";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-269' {
        attribute 'text' : 'String' = "When generation run is requested, the engineering model go shall compute for each standard the status of each clause from the standards mappings of the flows in scope.";
        attribute 'notes' : 'String' = "ADR-EMG-264, design N9 and 7.2. A clause with a satisfies mapping in scope is covered, one with only contributes or evidences mappings partly, one the statement of applicability marks not applicable n/a, one an external flow handles external, any other a gap. The scope is every flow, or the selected flows rolled up through their subflow steps; steps and mappings whose applies does not hold at the selected tier and bundles do not count (foundation always applies), nor retired mappings, nor, with confirmed-only, proposed ones. A step without a method binding is listed in unboundSteps (a gap, not an error).";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-270";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-270' {
        attribute 'text' : 'String' = "When generation run is requested, the engineering model go shall export the composed process documents as the process projection JSON.";
        attribute 'notes' : 'String' = "ADR-EMG-264. engprocess export writes engmod-process-projection/1: schema, root, modules (path, version, modelId, kind, title, root, local, dependencies alias to path), phases, roles, tools, artifactTypes, flows (with steps), methodBindings, standards (with clauses), applicability, mappings (source, layer process or method, clause, standard, relation, evidence, status, confirmed, note, applies), coverage, unboundSteps and diagnostics. Every reference is canonical, <module path>::ID, <module path>::PROC-ID/STEP or <module path>::STD-ID/CLAUSE; only what the selected publications expose is exported for a dependency, and the statements of applicability are the root module's. Lists are sorted by reference and diagnostic paths are relative to the model directory, so the export is reproducible; examples/process-family/repos/company/generated/PROCESS.json is regenerated by the validation gauntlet.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-271";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-271' {
        attribute 'text' : 'String' = "When release check is requested, the engineering model go shall report each flow whose version bump is smaller than its changes require.";
        attribute 'notes' : 'String' = "ADR-EMG-264, design 6.5. DiffFlow: MAJOR for a step added, removed or reordered, a changed kind, performer, accountable role, RAPID, criterion, successor, branch, target, tailoring or lock, a removed input or output and a removed mapping or changed relation; MINOR for an added mapping, input, output, an event type, owner, group or phase change and another mapping change; PATCH for wording and a mapping note. process.flow_version_unbumped is reported by engprocess versions --base <git ref> (normally the previous release tag) and by engws release-check, which also reports process.module_version_too_small when the tag bumps less than the largest flow change (below v1 a minor tag allows a major flow change).";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-272";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-272' {
        attribute 'text' : 'String' = "When generation run is requested, the engineering model go shall render the standards mappings of the process projection as one Gemara mapping document per standard.";
        attribute 'notes' : 'String' = "ADR-EMG-264, design 7.4. engprocess gemara --out-dir writes process-mapping-<standard>.yaml for each standard with a mapping that is not retired: source entries are the steps and method bindings (canonical references, entry type Control), target entries the clause IDs (entry type Guideline), one mapping per source and relation; satisfies is implements, contributes supports and evidences relates-to; a confirmed mapping has confidence High and any other Low. An OSCAL export of the mappings is not part of this change.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-273";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-273' {
        attribute 'text' : 'String' = "When mcp tool call is received, the engineering model go shall return the requested part of the process projection.";
        attribute 'notes' : 'String' = "ADR-EMG-264, design 6.6 and D17. The parts are a flow, a step, its criteria, the clauses of a step or the steps of a clause, and the coverage of the standards. process.flow (flowId), process.step (stepId), process.criteria (stepId), process.clauses (stepId or clauseId) and process.coverage (standardId, flowId, tier, bundle, confirmedOnly) compose like composition.resolve (lock check, module cache reuse) and accept a canonical reference, alias::ID of the root's dependencies or an ID one module defines; an ambiguous ID is an error that lists the canonical references.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-274";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-274' {
        attribute 'text' : 'String' = "When go api call is received, the engineering model go shall provide the process projection through the Go API.";
        attribute 'notes' : 'String' = "ADR-EMG-264. The Go API gives the process projection, the standards coverage, the flow version check and the Gemara mapping documents. api_process.go: LoadProcessProjection, ProjectProcessBundle, BuildProcessProjection, BuildProcessProjectionFromBundle, EncodeProcessProjection, ProcessCoverage, DiffProcessFlow, DiffProcessFlows, CheckProcessFlowVersions, LargestProcessBump and ProcessGemaraMappingDocuments, with the ProcessProjection* types; the model types of the documents are aliases in model_api.go (ProcessDocument, ProcessFlow, ProcessStep, MethodBinding, StandardMapping and the others).";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-275";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-275' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall load the optional kind fields of each requirement.";
        attribute 'notes' : 'String' = "ADR-EMG-275. The kind fields are kind (reaction, the default when absent, invariant, bounded-response, liveness or relational), forEach (a catalog term), deadline {bound, unit, clock}, until and after (events) and evidence (test, translation-validation or analysis). model.Requirement and CUE #Requirement carry them, #RequirementDeadline is the deadline; kind is any text in the schema, so an unknown kind loads and requirement.kind_unknown reports it, while evidence is a closed list the schema checks. model.RequirementKindOf gives the effective kind and model.ResolveMachineVariable resolves a clock written MACHINE-ID.variable or as the bare name of the one machine variable that has it. Every field is optional, so a model without them loads unchanged.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-276";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-276' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each requirement whose kind fields break a requirement kind rule.";
        attribute 'notes' : 'String' = "ADR-EMG-275. requirement.kind_unknown (a kind none of the five), requirement.deadline_missing (bounded-response without deadline), requirement.deadline_invalid (a bound that is not positive, a unit that is not a catalog term, a clock that is not an Integer variable of a local machine), requirement.order_unresolved (until or after names no catalog or behavior event), requirement.foreach_unresolved (forEach names no catalog term), requirement.relational_evidence_missing (relational without evidence) and requirement.kind_mismatch_hint (no kind, and the text says always, never, shall not, eventually or within; an explicit kind, reaction included, answers it; retired and rejected requirements are not asked). Each is a warning of validate.Bundle with the tier row WWWEE (the hint WWWWW); the rules were in rollout at warn in v0.16 and at enforce-new in v0.17 and are enforced since v0.18, so a finding is an error at product and operational unless a located POA&M defers entry defers it, as for every tier-keyed code. Imported alias::REQ-* requirements and alias::ID references are not asked.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-277";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-277' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each requirement of kind invariant that no machine invariant lists.";
        attribute 'notes' : 'String' = "ADR-EMG-275, wired into behavior.requirement_unmodeled (REQ-EMG-172, row DDWWE). A requirement of kind invariant holds in every state, so only a behavior machine invariant whose requirements list it models it; appliesTo does not count, and a model without a machine is asked too, since the author opted in with the kind. A relational requirement relates two runs, so no single machine models it and it is exempt from the check; its evidence verifies it (REQ-EMG-276). Retired, rejected and derived requirements stay exempt; a bounded-response or liveness requirement is asked like a reaction.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-278";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-278' {
        attribute 'text' : 'String' = "When generation run is requested, the engineering model go shall show the kind fields of each requirement in the architecture document and the trace matrix.";
        attribute 'notes' : 'String' = "ADR-EMG-275. The section of a requirement in the traceability appendix of the architecture document lists the kind fields it writes as an AsciiDoc labeled list after its text (Kind, For each, Deadline as within bound unit, clock clock, Until, After, Evidence); a trace matrix row carries kind, forEach, deadline {bound, unit, clock}, until, after and evidence. A field the requirement does not write is left out of both, so the documents of a model without kind fields do not change.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-279";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-279' {
        attribute 'text' : 'String' = "When mcp tool call is received, the engineering model go shall return the kind fields of a requirement and their authoring rules.";
        attribute 'notes' : 'String' = "ADR-EMG-275. requirements.get returns the requirement with the kind fields it writes and kind, its effective kind (reaction when it writes none). model.authoringContract (engineering-model.authoring.v11) lists kind, forEach, deadline, until, after and evidence in the requirement field set, the requirementDeadline field set (bound, unit, clock), the enums requirement.kind and requirement.evidence, a field rule for the kinds and the tier and rollout rows of the seven codes.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-285";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-285' {
        attribute 'text' : 'String' = "When generation run is requested, the engineering model go shall report the generated Quint checks that cover each requirement that uses a requirement kind field.";
        attribute 'notes' : 'String' = "Issue #36, Quint half. A requirement with kind invariant is checked in every state by the inv_ val of each machine invariant that lists it (the existing naming), which engquint check runs and verifies like any invariant. A requirement uses a kind field when its kind is not reaction or it sets forEach, deadline, until or after; it belongs to a machine when its appliesTo names the machine, a state or a transition of it, or a state, transition or invariant of the machine lists it. The result of the generator (Result.Requirements, the facade QuintRequirementCheck) holds one entry per requirement and machine with the kind, the val and temporal names that check it and a note; engquint generate and engquint check print them. An unknown kind is the error quint.invalid_requirement; a requirement with a kind field that belongs to no machine is reported as generating nothing.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-286";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-286' {
        attribute 'text' : 'String' = "When generation run is requested, the engineering model go shall check that the response of a bounded-response requirement comes within the bound of its deadline clock.";
        attribute 'notes' : 'String' = "Issue #36. The clock is the machine variable deadline.clock names, resolved like model.ResolveMachineVariable (MACHINE-ID.variable or a bare name): an Integer variable of the machine is used as it is (a step advances the deadline by its increase, a decrease is no tick); a variable of another machine is the error quint.clock_elsewhere; a clock no machine declares adds the step counter v_<clock> to the machine (requirement.deadline_invalid warns about it), counted up to one more than the largest bound so the state space stays finite. The monitor dl_<requirement> holds the clock ticks since the obligation opened, -1 when none is open, and stops one past the bound. A transition on an event the requirement's appliesTo names is a trigger and opens the obligation at 0 (without such an event the obligation opens with the scope: in the initial state or on the after event); entering a linked state or taking a linked non-trigger transition is the response and closes it, and so does the until event. A trigger is never its own response. The check val deadline_<requirement> = dl_<requirement> <= bound is in File.Invariants with kind deadline, so run and verify mode check it and its result is formal evidence for the requirement. A missing deadline (quint.deadline_missing), a bound that is not a whole number from 1 (quint.invalid_deadline), a clock that is not an Integer variable (quint.type_mismatch) and a requirement with no response in its machine (quint.response_missing) are errors.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-287";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-287' {
        attribute 'text' : 'String' = "When generation run is requested, the engineering model go shall check a liveness requirement as a temporal property under weak fairness in verify mode only.";
        attribute 'notes' : 'String' = "Issue #36. The temporal property live_<requirement> = weakFair(step, <all variables>) implies always(<trigger> implies eventually(<response or the until event>)), or eventually(<response>) when the obligation opens in the initial state; triggers and responses are those of a bounded-response requirement. The declared fairness is weak fairness of step: in a state where some transition is enabled, one is eventually taken. Apalache cannot check fairness (\"Handling fairness is not supported yet\"), so engquint check verifies each temporal property with quint verify --backend=tlc, which runs TLC from the jar of the pinned Apalache distribution under QUINT_HOME without a download; TLC explores the whole state space and writes no ITF file, so the counterexample is read from its text output. Run mode cannot check a temporal property: its run step has the status not-checked and the message not checked in run mode, it is no evidence and it does not fail the check. Under fairness a self-loop that changes no variable is a stuttering step.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-288";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-288' {
        attribute 'text' : 'String' = "When generation run is requested, the engineering model go shall quantify the checks of a forEach requirement over its catalog set.";
        attribute 'notes' : 'String' = "Issue #36. The machine invariants that list the requirement, its deadline val and its temporal property become each_<set>.forall(elem => ...). The catalog lists no members of a set, so pure val each_<set> = Set(\"<forEach ID>\") holds one representative element; no machine variable depends on the element, so the check of that element is the check of every element. Per-element checks need a member list in the catalog, which this change does not add. A forEach that is no catalog entry is quint.unresolved_reference; two set IDs with one val name are quint.name_collision.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-289";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-289' {
        attribute 'text' : 'String' = "When generation run is requested, the engineering model go shall add a scope history variable to the machine of a requirement with until or after.";
        attribute 'notes' : 'String' = "Issue #36. The history variable sc_<requirement> is true while the scope is open: false at the start when after is set (true otherwise), true after a transition on the after event, false after a transition on the until event (the scope exit), unchanged after any other step. The invariants that list the requirement become sc_<requirement> implies (<expression>); the deadline and liveness obligations only open inside the scope and the until event ends them. All requirements one machine invariant lists must have the same after, until and forEach (quint.scope_conflict otherwise: one val holds in one scope). An after event no transition of the machine is on would keep the scope closed and every scoped check vacuous, so it is the error quint.scope_event_missing. A reaction requirement with a scope gets the history variable and no check of its own.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-290";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-290' {
        attribute 'text' : 'String' = "When generation run is requested, the engineering model go shall report a relational requirement as having no Quint output.";
        attribute 'notes' : 'String' = "Issue #36. A relational requirement compares two runs, which no single machine can express (no hyperproperty checking in Quint). It is never planned into a machine; the generator report (and engquint generate and check) says relational: no Quint output, a relation between two runs is not a property of one machine; verified by <evidence>. A machine invariant that lists a relational requirement is no evidence for it: the requirement is left out of the invariant's requirements and the warning quint.relational_not_modeled says so.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-291";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-291' {
        attribute 'text' : 'String' = "When generation run is requested, the engineering model go shall generate a byte-identical Quint module for a model whose requirements use no requirement kind field.";
        attribute 'notes' : 'String' = "Issue #36. A requirement without kind is a reaction. kind reaction and evidence change no generated Quint; only another kind, forEach, deadline, until or after do. The golden module of the payments fixture is unchanged by the requirement kinds.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-292";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-292' {
        attribute 'text' : 'String' = "When generation run is requested, the engineering model go shall generate the data model diagrams of the README, the data model reference from the canonical CUE schema and the engine reference from the engine code.";
        attribute 'notes' : 'String' = "go run ./cmd/engdatamodel reads the record shapes of every document definition of the embedded CUE schema (internal/datamodel). A node is a record kind with its YAML list and ID prefix; a prefix is required when the schema id pattern enforces it. An edge is a reference field from the reference table, which says whether the validator resolves the field, it is a convention, or composition resolves it. Every shape is in exactly one family or is a detail or container of one; a new shape, a stale table entry or an unknown target fails the build with its path. The diagrams are written between markers in README.md, one block per picture, and the tables to docs/data-model.md. go run ./cmd/engreference writes docs/reference.md from the engine code (internal/reference): the described diagnostics of validate.RuleDocs with their tier row and remedy, the required switches, the tier policy, the rule rollout, the schema versions, every command of cmd/ with the text it prints for -h and the MCP tools; and docs/health-report.schema.json, the published copy of the schema internal/health embeds. docs/ holds only generated files.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-293";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-293' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall load the optional strategy documents of each module.";
        attribute 'notes' : 'String' = "ADR-EMG-293. The strategy documents are needs, intelligence, strategy, measures, roadmap, capacity and traceLinks, each optional for every module kind and decoded strictly into the Bundle (model.NeedsDocument and the other strategy types); internal/model/schema/needs.cue, intelligence.cue, strategy.cue, measures.cue, roadmap.cue, capacity.cue and tracelinks.cue are closed definitions over the common blocks #RecordCore (id and infoClass required), #InfoClass, #Provenance, #Target, #Scope and #PeriodDate. A module of kind strategy names only the catalog, decisions and strategy documents and has no requirement switches. The authoring contract is engineering-model.authoring.v12.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-294";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-294' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each strategy reference that names no record of the prefix its field takes.";
        attribute 'notes' : 'String' = "ADR-EMG-293. model.NewStrategyIndex lists every record and reference of the strategy documents with the prefixes the field takes (drives to VIS-, MSN-, GOAL-, OBJ-; capability to CAP-; horizon to a roadmap bucket; decision to a decision). The local pass of validate.Bundle reports strategy.reference_unknown for a wrong prefix or an ID no document of the model defines, strategy.dependency_undeclared for an alias:: that names no declared dependency and strategy.duplicate_id for a record ID defined twice; the horizon is judged only when the roadmap has buckets. The codes are opt-in: they fire only on the strategy documents.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-295";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-295' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall resolve each strategy reference to a dependency through the publications that the dependency selects.";
        attribute 'notes' : 'String' = "ADR-EMG-293. A module with strategy documents resolves, as imports without a subsystem, the dependencies its references name (alias::CAP-X); a module of kind strategy resolves every dependency it declares. The composed pass reports strategy.reference_unknown for an ID the dependency does not define and strategy.reference_unpublished for one no selected publication exposes. Publications gain the strategy facet, which exposes records of the strategy documents. The atlas industries example adds the company strategy module, which composes over the portfolio and the two products.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-296";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-296' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each stable ID whose prefix the prefix registry gives to another document or reserves.";
        attribute 'notes' : 'String' = "ADR-EMG-293. The prefix registry (model.StrategyPrefixes, the authoring contract stableIdentifiers.registry) gives each strategy record kind its prefix and the documents that may define it, and reserves NSET-, MIS-, CRD-, CMP-, CMO-, TEC-, OPP-, THEME-, INT- and WS- for planned records (PRIN- and POL- went to the governance document, ADR-EMG-294). The prefixes of other documents (PH-, ROLE-, ASM-) are not taken: strategy phases are CPH-, assessments ASMT-. model.prefix_reserved can fire on an existing model, so it entered the rollout table at warn (v0.17); v0.18 promoted it to enforce-new (it is neither core nor non-deferrable), and v0.19 enforces it: a finding is an error at every tier, which no POA&M defers entry defers.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-297";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-297' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each trace link whose type, version pin or review record is not consistent.";
        attribute 'notes' : 'String' = "ADR-EMG-293. A trace link (LNK-) joins a record to an entity of the model or to a dependency (alias::CAP-X) by a type. delivers joins an initiative or bet to a capability and providedBy a need to a capability (strategy.link_type_mismatch); a link to a dependency is pinned to the dependency version (strategy.link_version_mismatch); an accepted link records reviewedBy (an actor or stakeholder of the model) and reviewedOn (strategy.link_review_unrecorded); a claimed link is strategy.link_claimed_only, a warning. The rules mirror those of the requirement links.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-298";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-298' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall warn about each strategy statement that does not start with a verb or that reverses its means-end link.";
        attribute 'notes' : 'String' = "ADR-EMG-293. statement.verb_first is a heuristic (validate.VerbFirst): the statement of a vision, mission, goal or objective, and the title of an initiative, bet, work package or hand-off, starts with a word that is no determiner, number, gerund, past form or plural. coherence.means_end: a goal or objective drives a record that is not broader on the ladder (vision and mission 1, goal 2, objective 3) or says the same. Both are warnings.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-299";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-299' {
        attribute 'text' : 'String' = "When mcp tool call is received, the engineering model go shall return each strategy record as an entity of its kind and each trace link as an edge of its type.";
        attribute 'notes' : 'String' = "ADR-EMG-293. BuildEntityIndex reads the strategy documents with their own kinds (a needs stakeholder is stakeholder, not naf_stakeholder), keeps acceptance criteria as fields and adds each trace link as an edge of type trace_link whose via is the link type, also to a dependency capability. graph.search lists the records as nodes and the trace links and record references as edges; model.entity and model.list return a record by ID and kind.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-300";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-300' {
        attribute 'text' : 'String' = "When go api call is received, the engineering model go shall provide the strategy record types with their checks through the Go API.";
        attribute 'notes' : 'String' = "ADR-EMG-293. strategy_api.go aliases every exported type of internal/model/strategy_types.go at the root (NeedsDocument, Goal, TraceLink and the others; no name clashes with the root, so none is renamed), with StrategyIndex, StrategyRecord, StrategyRef, PrefixRule and StrategyImport, and wraps the engine code a strategy tool reuses: HasStrategyDocuments, NewStrategyIndex, StrategyPrefixes, PrefixRuleOf (internal/model) and VerbFirst, StrategyRemedy, StrategyImportDiagnostics (internal/validate). It adds no validation rule. model_api.go gains the aliases of the health, machine and code coverage types the facade missed, so every exported type reachable from Bundle and the other model roots has an alias.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-301";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-301' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall accept the acceptance of a decision by an AI agent and report it for audit while the accepted tier decision turns the AI decides option on with a risk accepted by a person.";
        attribute 'notes' : 'String' = "ADR-EMG-301. The accepted tier decision that lifecycle.tierDecision names turns the option on with the lines AI decides: yes and AI decides risk: RISK-<ID>, when that risk of the model is recorded accepted (status accepted or response accept) and AcceptanceRefs.Resolves holds (a complete acceptedBy of a person, its owner when it has one). An AI agent (AcceptanceRefs.IsAIActor: an AI model id, a provider/model id, an engineering-flow agent, an ACT-* actor of kind agent or whose ID or name has the word ai, llm, agent or assistant; not a bot account or an actor of kind system) may then accept a decision with acceptedBy role ai-decides and independence same-model or other-model: no acceptance.actor_not_person, no model.invalid_acceptance at the review independence, and acceptance.ai_decided (warning) at its acceptedBy.actor naming the decision, the agent, the date and the risk, the list a person audits. AcceptanceRefs.Resolves stays person-only, so a decisionRef to such a decision resolves no risk acceptance. Without the risk so accepted the option is off and the message of acceptance.actor_not_person says why. The rule fires only on a record with role ai-decides, which no released model writes, so it needs no rollout (optInCodes).";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-302";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-302' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall reject the acceptance by an AI agent of each risk, threat scenario, tier decision, information class decision and decision that sets the AI decides option, also while the option is on.";
        attribute 'notes' : 'String' = "ADR-EMG-301. aiExcluded: a DEC-TIER-*, DEC-INFO-CLASS or DEC-INFO-CLASS-* decision (whatever its status) and a decision whose text has an AI decides: or AI decides risk: line; risks and threat scenarios keep the person rules unchanged. Each is acceptance.actor_not_person (error, rank 0) whose message says the record always needs a person, even with AI decides on. An AI acceptance of another decision without role ai-decides is acceptance.actor_not_person too (the role tells a record made under the option from one that was not), and one with a person's independence (author, other-person) is model.invalid_acceptance. A bot account and an actor of kind system are no AI agent: the person rules apply to them.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-303";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-303' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each acceptance by an AI agent dated on or before the acceptance of a tier decision with an explicit AI decides: no line.";
        attribute 'notes' : 'String' = "ADR-EMG-301. The grace applies only with an explicit AI decides: no line in the accepted tier decision that lifecycle.tierDecision names: an AI-decided acceptance (role ai-decides) dated on or before the acceptedBy.date of that tier decision stays valid and is acceptance.ai_decided_while_off (warning), so a person reviews it and records their own acceptance; one dated after that date, or without a calendar date, is acceptance.actor_not_person (the message says AI decides is off). A project whose tier decision never had the line gets the error: every acceptance by an AI agent is acceptance.actor_not_person, whatever its date (REQ-EMG-233). The engine cannot read when the option was on from the model; the acceptance date of the tier decision is the bound the person sets when turning it off, and git history is the evidence of the dates.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-304";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-304' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each requirement that an AI agent approved under the AI decides option.";
        attribute 'notes' : 'String' = "ADR-EMG-301. A requirement has no approval record, only its status; the smallest sound record of an AI approval is a notes line AI approved: <agent> <YYYY-MM-DD>, which an agent writes when it sets status approved under the option. With lifecycle the line is acceptance.ai_decided (warning) at requirements[i].notes while the option is on, acceptance.ai_decided_while_off (warning) once an explicit AI decides: no line turned it off (REQ-EMG-303) for an approval dated on or before the acceptance of the tier decision, and otherwise the approval does not count: a requirement with a status past proposed is lifecycle.requirement_unapproved (tier keyed, an error from product) at its status. A requirement without the line is not listed.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-310";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-310' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each field of the electronics document that names no record of the kind the field takes.";
        attribute 'notes' : 'String' = "ADR-EMG-310. documents.electronics is an optional document (internal/model/schema/electronics.cue, #ElectronicsDocument) with boards (BRD-), blocks (BLK-), ports (PORT-), rails (RAIL-), net classes (NC-), layout constraints (CON-), parts (PART-) and verifications (VER-, shared with the control verifications), plus generate. The hardware interface gains speedHz and signals, the requirement gains kind parametric and quantity. Its IDs join model.duplicate_id and become appliesTo targets. electronics.reference_unknown is an error at every tier; the electronics rules are opt-in and need no rollout.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-311";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-311' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each KiCad schematic or netlist file of a board that it cannot read within the file, sheet and nesting limits.";
        attribute 'notes' : 'String' = "ADR-EMG-310. internal/kicad reads the .kicad_sch s-expressions (iteratively, at most 256 nested lists and 4 Mi nodes) and the kicadxml netlist (encoding/xml), each file a regular file inside the model folder, not a symlink and not behind a symlinked folder, at most 8 MiB, at most 512 sheet files and 32 levels, with sheet cycles refused. Connectivity comes from the netlist only: without one the net checks do not run (electronics.netlist_missing, a warning), and a netlist whose references are not the schematic's is electronics.netlist_stale.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-312";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-312' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each schematic sheet below the root and each symbol of a board that is in no block of the model.";
        attribute 'notes' : 'String' = "ADR-EMG-310. A sheet below the root carries EM_BLOCK or inherits it from a parent sheet below the root; a block that names a sheet without its marker is electronics.block_marker_missing, a sheet in no block electronics.sheet_orphan. The root sheet is in the block whose sheet is /. A symbol is in its own EM_BLOCK or its sheet's block, else electronics.symbol_orphan (power symbols are left out). A sheet EM_BLOCK of a block of another sheet, or a block sheet the schematic lacks, is electronics.block_sheet_mismatch.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-313";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-313' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each EM_BLOCK, EM_IF, EM_REQ and EM_PART value of a schematic that names no record of its kind.";
        attribute 'notes' : 'String' = "ADR-EMG-310. EM_BLOCK takes a BLK-*, EM_IF one or more HWIF-*, EM_REQ one or more REQ-*, EM_PART one PART-*, comma-separated; a value of another kind says which kind it is. The code is electronics.link_unknown, an error at every tier.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-314";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-314' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each port whose connector pin is not on its net and each hardware interface signal net that no part with its EM_IF reaches.";
        attribute 'notes' : 'String' = "ADR-EMG-310. A port signal must be a signal of its interface with that net (electronics.port_signal_mismatch, model), a signal of an interface with ports for others but none for it is electronics.signal_without_port (a warning); in the netlist the connector pin of a port must be on the port net (electronics.port_net_mismatch: swapped pins); each symbol with EM_IF has a pin on at least one signal net and each signal net has a pin of at least one such symbol, so a pull-up may carry EM_IF (electronics.interface_net_unconnected).";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-315";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-315' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each rail whose loads with the margin exceed its maximum current and each power input pin on a net that is no rail and no ground net.";
        attribute 'notes' : 'String' = "ADR-EMG-310. sum(loads[].currentA) x (1 + marginPct/100) > maxCurrentA is electronics.rail_overloaded (marginPct defaults to 20); a power_in pin of the netlist on a net that is no rail net and not in groundNets (default GND) is electronics.power_pin_unrailed.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-316";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-316' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each rail whose voltage band leaves a parametric requirement that applies to it or the rated range of a supply pin on it.";
        attribute 'notes' : 'String' = "ADR-EMG-310. A rail band is nominalV +/- tolerancePct. A kind: parametric requirement with quantity.unit V and the rail in appliesTo is electronics.rail_out_of_requirement when the band leaves min..max; a part supply pin (by lib pin name) on the rail is electronics.supply_voltage_out_of_range when the band leaves minV..maxV. A parametric requirement without a bounded quantity is requirement.quantity_missing (the requirement kind tier row).";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-317";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-317' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each pair of parts with one I2C address on one I2C bus.";
        attribute 'notes' : 'String' = "ADR-EMG-310. In the model two parts with one i2c.address on one interface are electronics.i2c_address_duplicate; in the netlist the bus of an I2C interface is the net of its SDA signal and two symbols whose parts have one address on it are the same code.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-318";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-318' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each part without its identity fields and each symbol whose part number differs from its part.";
        attribute 'notes' : 'String' = "ADR-EMG-310. A part needs mpn, manufacturer, lifecycle and exportClass (electronics.part_incomplete); a symbol with EM_PART and an MPN other than the part mpn is electronics.part_mismatch; a symbol with an MPN but no Manufacturer is electronics.symbol_part_incomplete (a warning).";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-319";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-319' {
        attribute 'text' : 'String' = "When generation run is requested, the engineering model go shall write the KiCad custom rules of the layout constraints and report a committed rules file that differs from them.";
        attribute 'notes' : 'String' = "ADR-EMG-310. engkicad rules writes electronics.generate.kicadRules: (version 1), a generated header and one rule per constraint with the condition A.NetName == pattern of its net class and the constraint with its bound (default max for length, skew and via_count, else min). Units are mm, mil and in, ps for length and skew only, because KiCad 10 rejects a whole file with another unit; a unit that does not fit or a pattern with a quote is electronics.constraint_invalid. engkicad rules --check and the model check report a stale file as electronics.generated_stale.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-320";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-320' {
        attribute 'text' : 'String' = "When generation run is requested, the engineering model go shall show each block that realizes a requirement as a hardware trace item and each electronics verification with its result.";
        attribute 'notes' : 'String' = "ADR-EMG-310. The code inference adds a kicad_sheet item per block with parts, linked to the requirements in block.requirements and in appliesTo of the block, and a kicad_symbol item per symbol with EM_IF, EM_REQ or a port; the trace matrix lists them as code refs with their kind. A VER- verification is a check of the trace: erc and drc pass when their kicad-cli JSON report has no error, netlist when the board has no error finding, others from their result file; a missing report is not-run.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-321";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-321' {
        attribute 'text' : 'String' = "When generation run is requested, the engineering model go shall write the Rust constants of the hardware interfaces and report a committed constants file that differs from them.";
        attribute 'notes' : 'String' = "ADR-EMG-310. engkicad rust writes electronics.generate.rustConstants: a Pin struct with documented fields (connector, pin, signal, net) and a module per hardware interface with SPEED_HZ, one Pin const per port named by the port ID (PORT_J1_SDA, so a moved pin changes the value, not the name) and one <PART-ID>_ADDR const per I2C part. engkicad rust --check and the model check report a stale file as electronics.generated_stale.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-322";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-322' {
        attribute 'text' : 'String' = "When generation run is requested, the engineering model go shall show one trace row for each hardware interface with its hardware and its software and report each interface that only one side implements.";
        attribute 'notes' : 'String' = "ADR-EMG-310. In a model with documents.electronics the trace matrix gains interfaces: per HWIF its ports, the kicad_symbol items whose EM_IF names it or that carry its port, the code with ENGMODEL-LINKS to it or to its softwareInterfaceRef (Rust included), and a status both, hardware-only, software-only or none. architecture.interface_one_sided reports hardware-only and software-only with the tier row WWWEE.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-323";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-323' {
        attribute 'text' : 'String' = "When generation run is requested, the engineering model go shall read the board file of each board with a pcb and report each fitted symbol without its footprint, each footprint without a symbol that is not board-only, each footprint that is not the symbol's or the part's, each pad not on its netlist net and a copper layer count or outline that is not the board's.";
        attribute 'notes' : 'String' = "ADR-EMG-323. internal/kicad reads the .kicad_pcb with the bounded parser (footprints with reference, library ID, side, position, attributes and pad nets; the copper layers; the Edge.Cuts outline; the title block). Codes electronics.footprint_missing, footprint_extra, footprint_mismatch, pcb_net_mismatch, pcb_stackup_mismatch.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-324";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-324' {
        attribute 'text' : 'String' = "When generation run is requested, the engineering model go shall read the kicad-cli DRC JSON report of each board with a board file and report each unrouted connection, violation and schematic parity item that no waiver of the drc verification accepts, at the severity of the tier.";
        attribute 'notes' : 'String' = "ADR-EMG-323. The drc verification evidence is read with kicad.ReadReport; violations map to electronics.drc_violation, unconnected_items to drc_unrouted, schematic_parity to drc_parity (tier row WWWEE), KiCad warnings to drc_warning; a waiver matches the type and an optional substring and needs a reason. A board file without a DRC report is drc_report_missing. The drc verification status is pass only without an unwaived error.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-325";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-325' {
        attribute 'text' : 'String' = "When generation run is requested, the engineering model go shall read the project file of each board with a board file and report each net class of an NC record that it lacks or assigns other nets, each project class no NC record names, each class default below a constraint and generated rules that KiCad does not read.";
        attribute 'notes' : 'String' = "ADR-EMG-323. kicad.ReadProject reads net_settings.classes and netclass_patterns; the class name is the NC ID. electronics.netclass_drift; a board.rules that is not <project>.kicad_dru is electronics.generated_stale; board.rules is also generated.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-326";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-326' {
        attribute 'text' : 'String' = "When generation run is requested, the engineering model go shall report each part with an end-of-life life cycle and no accepted decision that keeps it, and each part of a model with a board file without a footprint or value.";
        attribute 'notes' : 'String' = "ADR-EMG-323. A part gains footprint, value, lifecycle active/nrnd/eol/obsolete/unknown, lifecycleDecision, alternates (mpn, manufacturer), thermal and regulator data. electronics.part_eol (tier row WWWEE); electronics.part_incomplete gains footprint and value when a board has a pcb.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-327";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-327' {
        attribute 'text' : 'String' = "When electronics output is requested, the engineering model go shall read the kicad-cli BOM export of each variant of a board and report each fitted reference without an MPN or a manufacturer and each MPN with several values or footprints, and write the normalized BOM of each variant.";
        attribute 'notes' : 'String' = "ADR-EMG-325. board.bom is a path with {variant}; kicad.ReadBOM takes the columns by header and expands reference ranges. electronics.bom_incomplete and bom_inconsistent (tier row WWWEE). engkicad bom writes engkicad-bom/1 JSON and CSV per variant, sorted and without time stamps.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-328";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-328' {
        attribute 'text' : 'String' = "When generation run is requested, the engineering model go shall check the assembly variants of each board against the schematic and their BOM exports and report a variant whose DNP and substituted references are not the export's.";
        attribute 'notes' : 'String' = "ADR-EMG-323. A board has variants (name, default, dnp, substitutions); one is the default. electronics.variant_mismatch: no or several defaults, a repeated name, a reference the schematic lacks, a DNP reference fitted or missing in the export, a DNP in the export the model fits, a substitution without the part's MPN and footprint.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-329";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-329' {
        attribute 'text' : 'String' = "When generation run is requested, the engineering model go shall check the design package of each released board against its manifest and report a missing output, a file, source, variant or part that differs from its hash, a source or variant that is not listed, a revision that is not the board's and ERC or DRC that did not pass.";
        attribute 'notes' : 'String' = "ADR-EMG-324. A board has revision and release (status draft or released, dir, outputs). electronics.revision_mismatch (schematic, board file, manifest), release_incomplete, release_stale (source hashes stand for file times, which git does not keep), release_unclean. A verification of kind release passes when the package checks find no error. A manifest of format engkicad-release/2 also records the hash of each variant and of each part its BOM lines name (REQ-EMG-330); a format engkicad-release/1 manifest has no such records and is still read.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-330";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-330' {
        attribute 'text' : 'String' = "When electronics output is requested, the engineering model go shall run the kicad-cli exports of a board into its release folder and write a manifest with the sha256 of every file and source, of each variant of the board and of each part its BOM lines name, the KiCad version, the revision, the commit and the model elements.";
        attribute 'notes' : 'String' = "ADR-EMG-324. engkicad release runs kicad-cli with no shell in the model folder (--kicad-cli names a wrapper): schematic PDF, Gerbers, drill, positions and BOM per variant, STEP, fab and assembly drawings, ERC and DRC reports, the normalized BOMs and manifest.json (engkicad-release/2, which adds the sha256 of each variant and of each part the BOM lines name, with an empty hash for a named part the model lacks, so adding it later is a change; a rerun still reads engkicad-release/1). The package is made in a staging folder next to the release folder and swapped in only when it is complete, so a run that fails before the swap leaves the previous package; the swap removes only the files that the previous manifest of the same board lists, the manifest and the folders they leave empty. The model folder, a folder that holds a source of the board, a folder with files but no manifest, a manifest of another format or board, a file the manifest does not list and a listed path that leaves the release folder (absolute, or whose .. climbs out of it) are refused, and then nothing is removed; the swap opens the release folder through an os.Root of the model folder and removes through it, so a symlink inside the release folder, also one put in after the check, cannot lead a removal out of the release folder, and none at it or above it out of the model folder; a failed swap returns no manifest and removes the staging folder through the same root. A manifest lists at most 4096 files, sources and model records together, the most the release checks read: a package of more files, or a manifest of more entries, is refused before the swap, and the previous package stays.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-331";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-331' {
        attribute 'text' : 'String' = "When generation run is requested, the engineering model go shall report a rail supply that draws from no rail or loops, an LDO whose input is below its output plus its dropout and a regulator whose junction temperature exceeds its maximum.";
        attribute 'notes' : 'String' = "ADR-EMG-327. A rail has supply (kind ldo or switching, part, from, efficiencyPct); the demand of a rail is its loads plus the input currents of the rails it feeds, recursively. electronics.power_tree_invalid; regulator_dropout and regulator_thermal (tier row WWEEE); Tj = Ta + P x thetaJA, P = (Vin - Vout) x I + Vin x Iq for an LDO.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-332";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-332' {
        attribute 'text' : 'String' = "When generation run is requested, the engineering model go shall report each open-drain net without a pull-up, each IC supply pin without a decoupling capacitor on its sheet and each used connector pin without a port.";
        attribute 'notes' : 'String' = "ADR-EMG-327. electronics.pullup_missing and decoupling_missing (tier row WWWEE), connector_pin_unmapped (WWWWW). Parts are recognized by reference prefix (R, C, U/IC, J/P/CN) and pins by KiCad electrical type.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-333";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-333' {
        attribute 'text' : 'String' = "When generation run is requested, the engineering model go shall decide the result of a simulation verification from the measure of its ngspice output.";
        attribute 'notes' : 'String' = "ADR-EMG-327. A verification of kind simulation has measure (name, min, max, unit); the engine reads the first 'name = value' line of the evidence; pass within the limits, fail outside them or without the line, not-run without the file.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-334";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-334' {
        attribute 'text' : 'String' = "When generation run is requested, the engineering model go shall check the ports and rails of every board of a model and report a board-to-board mate whose pins do not carry the same interface signal on both boards.";
        attribute 'notes' : 'String' = "ADR-EMG-326. A port and a rail may name their board; a model has mates (id, interface, a and b with board and connector, pinMap). electronics.mate_pin_mismatch; a port without a board on several boards is port_net_mismatch; pull-ups count across boards.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-335";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-335' {
        attribute 'text' : 'String' = "When generation run is requested, the engineering model go shall report each layout constraint that names no reason and show each constraint as a hardware trace item at its rule.";
        attribute 'notes' : 'String' = "ADR-EMG-323. A constraint without reasons loads and is electronics.constraint_unreasoned; each constraint with a rule in a generated rules file is a trace item of kind kicad_rule implementing the requirements among its reasons.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-336";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-336' {
        attribute 'text' : 'String' = "When generation run is requested, the engineering model go shall mark each generated source with its owner unit, its generator and the links of each interface section, and report each interface whose only code is a generated file as one-sided.";
        attribute 'notes' : 'String' = "ADR-EMG-328. Every generated constants file carries ENGMODEL-OWNER-UNIT from electronics.generate.ownerUnit and ENGMODEL-GENERATED: engkicad <subcommand>; each interface section carries ENGMODEL-LINKS with the HWIF ID and its data objects. A file with the marker is the contract of its interfaces and never their implementation: architecture.interface_one_sided still fires when only a generated file links an interface. A hand-written file with the marker, or one whose marker names another subcommand, is electronics.generated_marker_foreign; a generated file that differs is electronics.generated_stale.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-337";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-337' {
        attribute 'text' : 'String' = "When generation run is requested, the engineering model go shall check the data objects of each hardware interface and report each data object no code of a unit on the interface links and each code item that links an interface and a data object it does not carry.";
        attribute 'notes' : 'String' = "ADR-EMG-328. A hardware interface lists dataObjects: [DATA-...]; an unknown ID is model.invalid_hardware_data_object. A unit on the interface owns hand-written code that links it; generated files and tests do not count. architecture.interface_data_unlinked and architecture.interface_data_undeclared have tier row WWWEE.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-338";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-338' {
        attribute 'text' : 'String' = "When electronics output is requested, the engineering model go shall write the constants of the hardware interfaces in C, Go, TypeScript, Python and SystemVerilog and the rules of each board with a rules path, read the trace markers of each, and report each such file that differs from them.";
        attribute 'notes' : 'String' = "ADR-EMG-328. engkicad c, go, ts, py and sv write electronics.generate.c (a C99 and C++ header with an include guard), .go (consts and a Pin struct), .ts (as const objects), .py (Final constants and a frozen dataclass) and .sv (a package of localparams per interface). engkicad rules also writes electronics.boards[i].rules. The code scanner reads the markers of a Rust module, a grouped Go var block, an exported TypeScript const and a SystemVerilog package.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-339";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-339' {
        attribute 'text' : 'String' = "When generation run is requested, the engineering model go shall load the simulators of each board with their level, source, unit, tool, configuration file and covered parts, reject a simulator whose kind, source or source fields do not hold, and report a simulator whose board or unit names no board or functional unit.";
        attribute 'notes' : 'String' = "ADR-EMG-329, ADR-EMG-331. electronics.simulators[] (SIM-*): board, kind firmware_emulator or host_model, source project (unit required; no tool, no covers) or external (tool with name, version and digest, and config required; no unit), covers, command. The CUE schema rejects the rest; an unknown board or unit is electronics.reference_unknown. A part may say firmwareVisible.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-340";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-340' {
        attribute 'text' : 'String' = "When generation run is requested, the engineering model go shall read the ENGMODEL-SIMULATES markers of the source files with the owner unit of each file, and report a marker that names an unknown board or part or that lies outside the in-project simulators of its board, and an in-project simulator whose unit carries no marker of its board.";
        attribute 'notes' : 'String' = "ADR-EMG-331. // ENGMODEL-SIMULATES: <BRD-ID>: <part>, <part> on any comment line of a source file; a part is a reference designator of a symbol of the board or a PART-* record with a symbol on it. electronics.simulator_marker_unknown (an error at every tier; also an unknown covers entry of an external simulator) and electronics.simulator_unit_missing (tier row DDWEE). engkicad check reads the markers of the code under the model folder.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-341";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-341' {
        attribute 'text' : 'String' = "When generation run is requested, the engineering model go shall report each board without a simulator and each board part the firmware sees that no simulator of the board covers, deferred at poc and prototype, a warning at mvp and an error from product.";
        attribute 'notes' : 'String' = "ADR-EMG-330, ADR-EMG-331. electronics.simulator_missing and electronics.simulator_part_uncovered, tier row DDWEE (a warning without a tier). The firmware sees a fitted IC (U, IC) that is no rail regulator and whose EM_IF names a hardware interface, whose part has an I2C address or that shares a signal net with another such IC; firmwareVisible on the part overrides it. Passives, connectors and power parts need no simulator.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-342";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-342' {
        attribute 'text' : 'String' = "When generation run is requested, the engineering model go shall report an external simulator whose tool has no exact version or a malformed digest, and a simulator whose configuration file is not a readable file inside the model folder.";
        attribute 'notes' : 'String' = "ADR-EMG-331. electronics.simulator_external_unpinned (tier row WWWEE): tool.version must be an exact release (latest, ranges and wildcards are not), tool.digest when set sha256:<64 hex> or sha512:<128 hex>. electronics.simulator_config_missing (tier row DDWEE): config missing, outside the model folder, a symlink or larger than 8 MiB.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-343";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-343' {
        attribute 'text' : 'String' = "When generation run is requested, the engineering model go shall show each board simulator in the trace matrix with the board parts it covers and the markers or configuration file that record them.";
        attribute 'notes' : 'String' = "ADR-EMG-331. The code index has one item of kind simulator per marker and per external simulator (its config file), linking the simulator, the board and the PART records it covers. The trace matrix has simulators: one row per simulator with board, kind, source, unit, tool@version, config, covers, parts, code and status covering or none.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-344";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-344' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall load each record of the enterprise or governance documents with its kind, prefix and source identity.";
        attribute 'notes' : 'String' = "ADR-EMG-294. documents.enterprise holds capabilityMaps (BCM-), businessCapabilities (BCAP-, a level 1 to 6, a map, a parent and an operating model), valueStreams (VS-, with stages STAGE that are parts VS-X/STAGE), dataDomains (DD-), orgUnits (ORG-) and applications (APP-, with the business capabilities they support and a fit); documents.governance holds obligations (OBL-), principles (PRIN-), policies (POL-, with clauses that are parts POL-X/1), guardrails (GR-) and decisionLevels (DRL-). Every record has #RecordCore, which gains extRef (the identity of the record in its source system, system:kind:ref) and xrefs (opaque references to other environments). #Standard gains origin, owner, status and standardisation; #Decision gains authority (level and decider); #DataObject gains domain. PRIN- and POL- leave the reserved prefixes of the registry for the governance document.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-345";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-345' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each reference of an enterprise, governance or decision record that names no record of the prefix its field takes.";
        attribute 'notes' : 'String' = "ADR-EMG-294. The enterprise and governance records join the strategy index (NewStrategyIndex) and its strategy.* reference checks, with the fields that name a record from the other documents: the authority of a decision, the owner of a standard and the domain of a data object. An owner names a ROLE-, ORG-, TEAM-, ACT- or STK- record; a part reference names VS-X/STAGE or POL-X/1. A system model without record documents is checked when one of these fields is set. The shared codes stay strategy.reference_unknown, strategy.duplicate_id and strategy.dependency_undeclared.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-346";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-346' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall accept a module of kind library that holds reference data without requirement switches.";
        attribute 'notes' : 'String' = "ADR-EMG-294. module.kind library requires only the catalog and decisions documents, has no requirement switches and no system documents, and imports every dependency it declares, like the kinds process and strategy.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-347";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-347' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each enterprise or governance record that needs an owner without one of its own or of a parent.";
        attribute 'notes' : 'String' = "ADR-EMG-295. ownership.owner_missing: a business capability of level 1 or 2, a value stream, an application, an obligation, a principle, a policy, a guardrail or a standard of origin organisation has no owner; a business capability below level 2 inherits the owner of its parent and is missing only when no parent up the chain has one (a parent of a dependency is judged in its own model). ownership.owner_unresolved: an owner written as text instead of an ID. Tier row WWEEE; a warning in v0.20, at enforce-new in v0.21 and enforced since v0.22 (ADR-EMG-095). Amended on 2026-12-19 by the v0.22.0 release (ADR-EMG-095): the notes and the verification criteria say the enforce stage of the promoted rules. Approved by the repository owner on 2026-12-19, verbatim \"start form the bottom and release everythgin and use the new release as you go up and merge all pr and approve anything your recommedn\", then \"you have my pre approval for doing anythign you need in my name accepted to merge the prs and release the new versions\", the owner's instruction to the supervising agent to release the engine and merge its pull requests, approving what the agent recommends; the agent recommends approving this amendment of the v0.22.0 release. Recorded by the supervising agent on the owner's instruction. On 2026-12-19 the owner also approved these six amended requirements by name: asked by the supervising agent \"Engine release v0.22.0 (PR #80) promotes 14 rules from 'enforce-new' to 'enforce' ... Do you approve the six refined requirements?\" (REQ-EMG-347, 348, 352, 354, 357 and 359; question written by the agent), the owner answered \"Approve all six (Recommended)\".";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-348";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-348' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each trace link to a business capability that states no fit.";
        attribute 'notes' : 'String' = "ADR-EMG-296. capability.fit_missing: a trace link whose to is a BCAP- record, local or alias::BCAP-, has no fit (direct or partial). A link to any other kind needs none; an objective target needs a fit by the schema; a capability an application supports may say a fit but needs none, because an application portfolio maps thousands of applications without one. Tier row WWEEE; a warning in v0.20, at enforce-new in v0.21 and enforced since v0.22 (ADR-EMG-095). Amended on 2026-12-19 by the v0.22.0 release (ADR-EMG-095): the notes say the enforce stage of the promoted rules. Approved by the repository owner on 2026-12-19, verbatim \"start form the bottom and release everythgin and use the new release as you go up and merge all pr and approve anything your recommedn\", then \"you have my pre approval for doing anythign you need in my name accepted to merge the prs and release the new versions\", the owner's instruction to the supervising agent to release the engine and merge its pull requests, approving what the agent recommends; the agent recommends approving this amendment of the v0.22.0 release. Recorded by the supervising agent on the owner's instruction. On 2026-12-19 the owner also approved these six amended requirements by name: asked by the supervising agent \"Engine release v0.22.0 (PR #80) promotes 14 rules from 'enforce-new' to 'enforce' ... Do you approve the six refined requirements?\" (REQ-EMG-347, 348, 352, 354, 357 and 359; question written by the agent), the owner answered \"Approve all six (Recommended)\".";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-349";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-349' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall resolve each reference to an enterprise or governance record of a dependency against the publications of the dependency.";
        attribute 'notes' : 'String' = "ADR-EMG-294. Publications gain the enterprise and governance facets; a part of a record (alias::VS-X/STAGE) is visible when its record is published. The composition resolves alias::ID of a dependency without a subsystem for the kinds process, strategy and library, so a module links to the records of a library it depends on and the library never names it.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-350";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-350' {
        attribute 'text' : 'String' = "When mcp tool call is received, the engineering model go shall return each enterprise or governance record as an entity of its kind for its ID or its source reference.";
        attribute 'notes' : 'String' = "ADR-EMG-294. BuildEntityIndex reads the enterprise and governance documents with their own kinds, keeps stages and clauses as fields and adds the references as edges. graph.search matches the extRef of a record (system:kind:ref) and returns it on the node. model.entity does not resolve an extRef, since its entityId takes an ID (deferred).";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-351";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-351' {
        attribute 'text' : 'String' = "When go api call is received, the engineering model go shall provide the enterprise architecture record types with their checks through the Go API.";
        attribute 'notes' : 'String' = "ADR-EMG-294. enterprise_api.go aliases the types of the enterprise and governance documents, ExtRef, XRef and DecisionAuthority at the root, with ModuleKindLibrary, HasRecordDocuments, OwnerPrefixes, EnterpriseDiagnostics and EnterpriseRemedy.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-352";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-352' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall warn about each superseded decision that names no successor or whose successor does not name it back.";
        attribute 'notes' : 'String' = "ADR-EMG-298. #Decision gains supersedes (a list of decisions) and supersededBy (one decision). decision.superseded_by_missing: a decision with status superseded has no supersededBy. decision.supersede_unlinked: the supersededBy names no local decision, or that decision does not list it in supersedes; a successor of a dependency (alias::) is judged in its own model. Tier row WWWEE; a warning in v0.20, at enforce-new in v0.21 and enforced since v0.22 (ADR-EMG-095). The decisions of this repository record the chain of ADR-EMG-030. Amended on 2026-12-19 by the v0.22.0 release (ADR-EMG-095): the notes say the enforce stage of the promoted rules. Approved by the repository owner on 2026-12-19, verbatim \"start form the bottom and release everythgin and use the new release as you go up and merge all pr and approve anything your recommedn\", then \"you have my pre approval for doing anythign you need in my name accepted to merge the prs and release the new versions\", the owner's instruction to the supervising agent to release the engine and merge its pull requests, approving what the agent recommends; the agent recommends approving this amendment of the v0.22.0 release. Recorded by the supervising agent on the owner's instruction. On 2026-12-19 the owner also approved these six amended requirements by name: asked by the supervising agent \"Engine release v0.22.0 (PR #80) promotes 14 rules from 'enforce-new' to 'enforce' ... Do you approve the six refined requirements?\" (REQ-EMG-347, 348, 352, 354, 357 and 359; question written by the agent), the owner answered \"Approve all six (Recommended)\".";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-353";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-353' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall resolve the links of strategy, process and decision records to the enterprise and governance records.";
        attribute 'notes' : 'String' = "ADR-EMG-299. A strategy serves one record or a list (RefList); an option is about any records; a goal depends on capabilities (CAP-, BCAP-) and is realized by policies (POL-); a goal, objective or diagnosis may be motivated by an obligation (OBL-); an objective says its measure in words when no MEAS- exists; a process flow realizes value stages (VS-X/STAGE); a step uses capabilities, follows guardrails (GR-) and cites whole standards (STD-); a value stage takes one entry, exit and value statement or a list of them (RefList); decisions and process records carry an infoClass. An owner written as an ID is a checked reference on every record (#OwnerRef).";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-354";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-354' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each missing accountability field at the severity of the tier of the model.";
        attribute 'notes' : 'String' = "ADR-EMG-299. The schema no longer requires a standard edition, a flow version or owner or an initiative owner; their absence is process.standard_edition_missing, process.flow_version_missing, process.flow_owner_missing and strategy.initiative_owner_missing. A decision with status draft is decision.draft, and its missing date, context, text or consequences decision.draft_incomplete, instead of the core errors model.invalid_decision_status and model.missing_decision_*. process.decider_missing gains a tier row. All have tier row WWEEE (a warning at poc and prototype, an error from mvp); the new codes were warnings in v0.20, at enforce-new in v0.21 and are enforced since v0.22 (ADR-EMG-095). A decision of another status without its text is still a core error. Amended on 2026-12-19 by the v0.22.0 release (ADR-EMG-095): the notes and the verification criteria say the enforce stage of the promoted rules. Approved by the repository owner on 2026-12-19, verbatim \"start form the bottom and release everythgin and use the new release as you go up and merge all pr and approve anything your recommedn\", then \"you have my pre approval for doing anythign you need in my name accepted to merge the prs and release the new versions\", the owner's instruction to the supervising agent to release the engine and merge its pull requests, approving what the agent recommends; the agent recommends approving this amendment of the v0.22.0 release. Recorded by the supervising agent on the owner's instruction. On 2026-12-19 the owner also approved these six amended requirements by name: asked by the supervising agent \"Engine release v0.22.0 (PR #80) promotes 14 rules from 'enforce-new' to 'enforce' ... Do you approve the six refined requirements?\" (REQ-EMG-347, 348, 352, 354, 357 and 359; question written by the agent), the owner answered \"Approve all six (Recommended)\".";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-355";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-355' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall load the classification, identity and handling fields of each value stream, value stage, data domain, application and obligation.";
        attribute 'notes' : 'String' = "ADR-EMG-302 to ADR-EMG-304 and ADR-EMG-306. A value stream gains category, group, valueProposition and stakeholders; a value stage extRef, refines and stakeholders; a data domain classes, home, scopes (class, present, description), markings, includes, excludes, concepts, why, createdBy, usedBy, placement (places and groups, a verdict each), platform, openQuestions and schemeMappings (scheme, to, whole, partial); an application userBase and applicationTypeReview; an obligation area, why, sources (#SourceLink label, url), dates (#KeyDate date, text), basis, confirmation and asks (of, asks, gives). Every field is the organisation's own words; the engine checks only the references among them (REQ-EMG-356). The Go types encode with the YAML names of the schema.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-356";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-356' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each stage a value stage refines and each capability that creates or uses the data of a data domain that names no record of the prefix its field takes.";
        attribute 'notes' : 'String' = "ADR-EMG-306, ADR-EMG-302. refines takes value stages (VS-X/STAGE, local or alias::); createdBy and usedBy take capabilities of either kind (CAP-, BCAP-, local or alias::). They are references of the strategy index, judged by the strategy reference rules: strategy.reference_unknown, strategy.dependency_undeclared and, in the composed pass, strategy.reference_unpublished. A stage is a record of the index with the extRef of its source.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-357";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-357' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each process step whose group names no step group of its flow.";
        attribute 'notes' : 'String' = "ADR-EMG-305. A flow gains stepGroups (id local to the flow, title, when) and a step group. process.step_group_unknown at process.flows[i].steps[j].group; a step group ID given twice in a flow is process.duplicate_id. A step group added, removed or changed, and a step that moves to another group, are MINOR changes of the flow version. process.step_group_unknown was a warning in v0.20, at enforce-new in v0.21 and is enforced since v0.22 (ADR-EMG-095): no tier row, so an error at every tier that no POA&M defers entry defers. Amended on 2026-12-19 by the v0.22.0 release (ADR-EMG-095): the notes and the verification criteria say the enforce stage of the promoted rules. Approved by the repository owner on 2026-12-19, verbatim \"start form the bottom and release everythgin and use the new release as you go up and merge all pr and approve anything your recommedn\", then \"you have my pre approval for doing anythign you need in my name accepted to merge the prs and release the new versions\", the owner's instruction to the supervising agent to release the engine and merge its pull requests, approving what the agent recommends; the agent recommends approving this amendment of the v0.22.0 release. Recorded by the supervising agent on the owner's instruction. On 2026-12-19 the owner also approved these six amended requirements by name: asked by the supervising agent \"Engine release v0.22.0 (PR #80) promotes 14 rules from 'enforce-new' to 'enforce' ... Do you approve the six refined requirements?\" (REQ-EMG-347, 348, 352, 354, 357 and 359; question written by the agent), the owner answered \"Approve all six (Recommended)\".";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-358";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-358' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall load the extension document and pass the values of each extension through unchanged.";
        attribute 'notes' : 'String' = "ADR-EMG-300. documents.extensions is optional for every module kind and may be split over files. #ExtensionDocument {schemaVersion, extensions: [#Extension]}; #Extension {namespace (lower-case words joined by dots), description, module (a mapping about the module), records (keyed by entity ID, any value)}. Bundle.Extensions (model.ExtensionDocument) holds them; every mapping is a map[string]any, so the values encode as YAML and JSON with sorted keys. The engine never interprets the values and never reads IDs or references out of them: an id inside them is no ID of the model.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-359";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-359' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each extension records key that names no entity of the module and each extension namespace given twice.";
        attribute 'notes' : 'String' = "ADR-EMG-300. extension.target_unknown: a records key that names no record of a record document, no part of one (VS-X/STAGE, POL-X/1), no process definition or step and no other entity with a stable ID of this module; a key with alias:: names none. extension.namespace_duplicate: a namespace an earlier extension of the module gives. Nothing else of an extension is checked. Both were warnings in v0.20, at enforce-new in v0.21 and are enforced since v0.22 (ADR-EMG-095); no tier row, so an error at every tier that no POA&M defers entry defers. Amended on 2026-12-19 by the v0.22.0 release (ADR-EMG-095): the notes and the verification criteria say the enforce stage of the promoted rules. Approved by the repository owner on 2026-12-19, verbatim \"start form the bottom and release everythgin and use the new release as you go up and merge all pr and approve anything your recommedn\", then \"you have my pre approval for doing anythign you need in my name accepted to merge the prs and release the new versions\", the owner's instruction to the supervising agent to release the engine and merge its pull requests, approving what the agent recommends; the agent recommends approving this amendment of the v0.22.0 release. Recorded by the supervising agent on the owner's instruction. On 2026-12-19 the owner also approved these six amended requirements by name: asked by the supervising agent \"Engine release v0.22.0 (PR #80) promotes 14 rules from 'enforce-new' to 'enforce' ... Do you approve the six refined requirements?\" (REQ-EMG-347, 348, 352, 354, 357 and 359; question written by the agent), the owner answered \"Approve all six (Recommended)\".";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-360";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-360' {
        attribute 'text' : 'String' = "If cue registry is unset, then the engineering model go shall report each dependency that must be fetched as composition.module_fetch_failed with the CUE_REGISTRY remedy.";
        attribute 'notes' : 'String' = "ADR-EMG-332. With no registry for a module, a dependency that must be fetched (not replaced by a workspace checkout and not reused from the module cache) fails with composition.module_fetch_failed; with CUE_REGISTRY unset or blank its message says that CUE_REGISTRY is not set and how to set it, and a person opts in by setting CUE_REGISTRY. No machine: a stateless outcome of one fetch, with no mode or state; verified by TestAFetchWithoutCUERegistrySaysHowToSetOne and TestTheFetchHintIsOnlyForAMissingRegistry.\nAI approved: claude-opus-5-5 2026-12-15 (ADR-EMG-301): the text as corrected after the review of pull request 67 (item A of ADR-EMG-332).";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-361";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-361' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each reference designator that two blocks of one board state, each block designator that the read schematic of its board does not put in that block, each connector designator that no port of its board names and, on a board whose blocks state designators, each port whose connector no block of the board states.";
        attribute 'notes' : 'String' = "ADR-EMG-333. A block may state the reference designators of the parts it owns on its board (electronics.blocks[].designators, optional, a list because one block owns several parts), and the Go model gives the block of a designator (ElectronicsModel.BlockOfDesignator, Block.HasDesignator) and of a port connector (ElectronicsModel.PortBlock, through ElectronicsModel.PortBoard: a port without a board resolves only in a model of one board). electronics.designator_duplicate (an error at every tier): a designator that an earlier block of the board, or the same block, states. electronics.designator_block_mismatch (an error at every tier, read from the schematic): a designator that is no symbol of the board or whose symbol is in another block. electronics.designator_unused (a warning at every tier): a connector designator (J, P or CN, model.IsConnectorDesignator) that no port of the board names; an IC or a passive needs no port. electronics.port_designator_unowned (tier row WWWEE): a port whose connector no block of its board states, on a board where a block states designators; a board whose blocks state none is not asked. A port without a board counts for every board when designator_unused looks for a port, and resolves to a block only in a model of one board. The lists may be partial: a designator that BlockOfDesignator does not find may still be in a block of the schematic. Each fires only on the new designators field, so they are opt-in codes and need no rollout. Proposed by the implementing agent. Approved by the repository owner (@labeth, role owner) on 2026-12-17, verbatim: \"Approve (Recommended)\", the answer the owner chose in the supervising agent's question dialog on decision 2 of pull request #74 (the question and its answer labels written by the agent). Human review by the repository owner (@labeth, role owner) on 2026-12-17 of pull request #74 at head 89a2c6b, verbatim: \"its reviewed\"; the commits after that head add only these records, the red checks of scripts/red-checks/block-designators.json and regenerated files.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-362";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-362' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall read each next entry of a flow step as a way out with the step it leads to and its condition.";
        attribute 'notes' : 'String' = "ADR-EMG-334. A next entry is a step ID, as before, or {to, when} with a short condition label, or {to, otherwise: true} for the way taken when no other condition holds; the schema (#FlowWay) takes when or otherwise, never both, and nothing else. FlowStep.Next is a FlowNext ([]FlowWay, a breaking change for a Go consumer, which reads the step IDs with Next.Steps() and each condition with FlowWay.When, Otherwise, Condition and Conditional; engmodel.NextSteps builds ways without conditions). YAML and JSON write a way without a condition as its step ID, so the output of a model without conditions does not change; a consumer of the JSON of the bundle or of an MCP result reads an object in next where a way states a condition. A when that is empty or only spaces is refused by the schema. The flow view labels are REQ-EMG-367. The authoring contract types next as list<string|object> of flowWay. No machine: a stateless reading of one document, with no mode or state; verified by TestFlowStepWaysCarryTheirCondition, TestFlowWayConditionAndConditional, TestFlowWaySchemaRefusesAnIncompleteWay, TestFlowWaysEncodeAsTheyAreWritten, TestFlowWaysEncodeAsTheyAreWrittenInYAML, TestFlowWaysRefuseAnUnknownShape and TestUnitPlacementsAndFlowWaysOfTheFacade. Proposed by the implementing agent; it needs the approval of a person. Approved by the repository owner on 2026-12-18, verbatim \"Approve all six (Recommended)\" in the supervising agent's question dialog on pull request #75; the owner reviewed the diff of pull request #75 at 49681c009c0d80e4d40371ff4f1b72f4d93632be (\"I've reviewed it\").";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-363";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-363' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each condition on the one way out of a flow step, each repeated condition of the ways out of a flow step and each way without a condition at a flow step whose other ways have one.";
        attribute 'notes' : 'String' = "ADR-EMG-334. behavior.flow_condition_single_way (a warning at every tier): a when or otherwise on the one way out of a step. behavior.flow_condition_duplicate (an error at every tier): a way whose when an earlier way of the step states (trimmed, without case, runs of spaces as one), or a second otherwise way. behavior.flow_condition_partial (a warning at every tier): at a step with several ways out of which one has when or otherwise, each way with neither; every way with a when and at most one otherwise way is no finding. Reported at authoredArchitecture.flows[i].steps[j].next[k] with a remedy; an imported alias:: flow is checked in its own model. Each fires only on a when or otherwise, so they are opt-in codes and need no rollout. No machine: a stateless check of one flow step, with no mode or state; verified by TestFlowConditionsAtAFork and TestFlowConditionsOfAReadableForkAreNoFinding. Proposed by the implementing agent; it needs the approval of a person. Approved by the repository owner on 2026-12-18, verbatim \"Approve all six (Recommended)\" in the supervising agent's question dialog on pull request #75; the owner reviewed the diff of pull request #75 at 49681c009c0d80e4d40371ff4f1b72f4d93632be (\"I've reviewed it\").";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-364";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-364' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each stack layer or continuum tier outside its vocabulary, each functional unit of the hardware layer, each hardware item above the hal layer and each interface carrier that is no hardware interface.";
        attribute 'notes' : 'String' = "ADR-EMG-335. A functional unit states stackLayer, deployableTo and defaultContinuum; a hardware item continuum and stackLayer; a deployment target and a referenced element continuum (a referenced element also with-users); a software interface carriedBy, the hardware interfaces (buses or network links) that carry it. The stack layers are hardware, hal, os, middleware and application (model.StackLayers, bottom to top; the cloud side reads hardware, IaaS, PaaS, services, SaaS); the continuum tiers the LF Edge ones constrained-device, smart-device, on-prem-dc, access-edge, regional-edge and central-dc (model.ContinuumTiers). model.invalid_stack_layer, model.invalid_continuum and model.invalid_interface_carrier are errors at every tier; architecture.layer_hardware_unit and architecture.hardware_item_above_hal warnings at every tier. An imported alias:: entity is checked in its own model. Each fires only on a field new in this release, so they are opt-in codes and need no rollout. No machine: a stateless check of field values, with no mode or state; verified by TestDeploymentOfValidLayersAndPlacementsIsClean, TestDeploymentValuesAndLayers, TestContinuumTiers, TestStackLayerRanks and TestArchitectureDocumentTakesLayersAndDeployment. Proposed by the implementing agent; it needs the approval of a person. Approved by the repository owner on 2026-12-18, verbatim \"Approve all six (Recommended)\" in the supervising agent's question dialog on pull request #75; the owner reviewed the diff of pull request #75 at 49681c009c0d80e4d40371ff4f1b72f4d93632be (\"I've reviewed it\").";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-365";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-365' {
        attribute 'text' : 'String' = "When go api call is received, the engineering model go shall give, for a deployment variant, the hosts, the continuum tiers and the source of the placement of each functional unit.";
        attribute 'notes' : 'String' = "ADR-EMG-335. engmodel.UnitPlacements(bundle, variant) composes a bundle with dependencies first, read-only as the model server's read tools do: lock check mode whatever ENGMOD_LOCK says, so no engmod.lock.yml or engmod.lock.local.yml is created or changed, and module cache reuse unless ENGMOD_MODULE_CACHE is set, with the workspace of the environment. A bundle already enriched is not enriched twice. No placement is given, and the answer is an error, when the composition does not resolve (a dependency that cannot be read or fetched) or has an error finding other than a composition.lock_* one (an unpublished alias::ID, a cycle, an unsatisfied contract); the error names the first three findings with code, path and message and how many more there are. It answers with AuthoredArchitecture.Placements(variant) of the composed architecture: \"\" is the default variant, or the placements outside a variant when none is default; an unknown variant is an error. For each functional unit, composed alias:: units included, the first that puts it on a host wins: a placement of the variant naming the unit, one of the variant naming its group, outside a variant a placement, deployed_to relationship or hosts list naming the unit, then a placement naming its group. Without one the source is default (the defaultContinuum of the product) or none. Each answer gives the hosts with their continuum, the distinct tiers, the variant whose placement applies and the paths of the placements. The placements, deployed_to relationships and hosts lists are indexed once per call. No machine: a stateless answer to one call, with no mode or state; verified by TestPlacementPrecedence, TestPlacementsOfTheDefaultAndAnUnknownVariant, TestDefaultVariant, TestAProjectPlacesComposedUnitsPerVariant, TestAnUnplacedUnitTakesTheProductDefault, TestUnitPlacementsAndFlowWaysOfTheFacade, TestUnitPlacementsOfAComposingProject, TestUnitPlacementsWritesNoLock, TestUnitPlacementsOfAnEnrichedBundle and TestUnitPlacementsOfAFailingComposition. Proposed by the implementing agent; it needs the approval of a person. Approved by the repository owner on 2026-12-18, verbatim \"Approve all six (Recommended)\" in the supervising agent's question dialog on pull request #75; the owner reviewed the diff of pull request #75 at 49681c009c0d80e4d40371ff4f1b72f4d93632be (\"I've reviewed it\").";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-366";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-366' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each placement of an unknown unit, group or host, each unit placed outside its deployable tiers and each deployment variant given twice or as a second default.";
        attribute 'notes' : 'String' = "ADR-EMG-335. architecture.placement_unknown (an entry of place that is no functional unit or group of the model or its composition), architecture.placement_host_unknown (an entry of on that is no deployment target or hardware item), architecture.variant_duplicate and architecture.variant_default_multiple are errors at every tier; architecture.placement_not_deployable is a warning at every tier, at the host of a placement, deployed_to relationship or hosts list whose tier a placed unit does not list in deployableTo, and at a defaultContinuum outside it. A unit without deployableTo or a host without a tier is not asked. An alias::ID entry the bundle does not have is left to the composition: the bundle composed as engdoc validates it has every unit, group and host a dependency publishes, and composition.unpublished_reference reports one no publication shows (place and on are reference fields of the deployment only; on of a machine transition is the event the machine checks report), so a bundle validated without its composition reports no placement_unknown for an alias::ID. Each fires only on a field new in this release, so they are opt-in codes and need no rollout. No machine: a stateless check of the deployment, with no mode or state; verified by TestDeploymentPlacementFindings, TestDeploymentOfValidLayersAndPlacementsIsClean, TestAnUnpublishedPlacementIsAnUnpublishedReference, TestATransitionOnAnUnpublishedEventIsReportedOnce and TestPlacementChecksOfAComposingProject. Proposed by the implementing agent; it needs the approval of a person. Approved by the repository owner on 2026-12-18, verbatim \"Approve all six (Recommended)\" in the supervising agent's question dialog on pull request #75; the owner reviewed the diff of pull request #75 at 49681c009c0d80e4d40371ff4f1b72f4d93632be (\"I've reviewed it\").";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-367";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-367' {
        attribute 'text' : 'String' = "When generation run is requested, the engineering model go shall label each way out of a flow step in a flow view with its condition.";
        attribute 'notes' : 'String' = "ADR-EMG-334. The view projection gives each edge of a way out of a step the condition of the way (view.Edge.Condition): its when, otherwise for the default way, or none; the Mermaid flowchart draws it as the edge label, after the kind of an async way (async: pressed), and a way without a condition keeps its plain arrow. engview and the other generators that draw flow views show the labels. No machine: a stateless projection of one view, with no mode or state; verified by TestRenderFlowLabelsTheWaysOfAFork. Proposed by the implementing agent; it needs the approval of a person. Approved by the repository owner on 2026-12-18, verbatim \"Approve all six (Recommended)\" in the supervising agent's question dialog on pull request #75; the owner reviewed the diff of pull request #75 at 49681c009c0d80e4d40371ff4f1b72f4d93632be (\"I've reviewed it\").";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-368";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-368' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall read the events each flow step raises.";
        attribute 'notes' : 'String' = "ADR-EMG-336. A flow step has the optional raises, a list of event IDs (behavior.events or catalog.events) in the order the events happen; FlowStep.Raises in Go, a list of strings in the CUE schema (#FlowStep), omitted from YAML and JSON when empty, so a flow without raises encodes as before. The composition qualifies the raises of a composed flow with the alias of the dependency and drops an entry its publication does not show. The authoring contract types raises as list<string>. No machine: a stateless reading of one document, with no mode or state; verified by TestFlowStepReadsTheEventsItRaises, TestFlowStepRaisesSchemaTakesAListOfIDs, TestFlowStepRaisesEncodesOnlyWhenSet and TestComposedRaisesAreQualifiedAndCheckedByTheComposition. Proposed by the implementing agent; it needs the approval of a person. Approved by the repository owner on 2026-12-19, verbatim \"start form the bottom and release everythgin and use the new release as you go up and merge all pr and approve anything your recommedn\", then \"i will accept your recommendations\" and \"you can record teh approval in my name\", the owner's instruction to the supervising agent, which recommends approving REQ-EMG-368 to REQ-EMG-373 of pull request #77; the owner reviewed the diff of pull request #77 at 2a98af4480ebcf459571ba4d40e7c2c8ca7606ea (\"Yes, I've reviewed them\", the owner's answer to the supervising agent's question \"Merging needs a person to have reviewed each merged diff; AI reviews don't count. Have you reviewed the diffs of engine #77, #78 and #79, engineering-flow #92 and architecture-tool #1 to #9?\"); the commits after that head add only these records and regenerated files.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-369";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-369' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each event a flow step raises that names no declared event.";
        attribute 'notes' : 'String' = "ADR-EMG-336. A declared event is one of behavior.events or catalog.events. behavior.raises_unknown_event, an error at every tier, at authoredArchitecture.flows[i].steps[j].raises[k] with a remedy; a blank entry is unknown too. An alias::EVT entry the bundle does not have is left to the composition, which reports one no selected publication shows as composition.unpublished_reference (raises is a reference field), so it is reported once; an imported alias:: flow is checked in its own model. In rollout at warn in v0.22 (engineRollouts, ADR-EMG-095): through Bundle a finding is a warning with maturity warn, an error when lifecycle.raise names the code; enforce-new planned for v0.23. No machine: a stateless check of one flow step, with no mode or state; verified by TestRaisesOfAnUnknownEventIsAnError, TestImportedFlowsRaiseButAreNotChecked, TestRaisesRulesAreAtWarnThroughBundle and TestComposedRaisesAreQualifiedAndCheckedByTheComposition. Proposed by the implementing agent; it needs the approval of a person. Approved by the repository owner on 2026-12-19, verbatim \"start form the bottom and release everythgin and use the new release as you go up and merge all pr and approve anything your recommedn\", then \"i will accept your recommendations\" and \"you can record teh approval in my name\", the owner's instruction to the supervising agent, which recommends approving REQ-EMG-368 to REQ-EMG-373 of pull request #77; the owner reviewed the diff of pull request #77 at 2a98af4480ebcf459571ba4d40e7c2c8ca7606ea (\"Yes, I've reviewed them\", the owner's answer to the supervising agent's question \"Merging needs a person to have reviewed each merged diff; AI reviews don't count. Have you reviewed the diffs of engine #77, #78 and #79, engineering-flow #92 and architecture-tool #1 to #9?\"); the commits after that head add only these records and regenerated files.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-370";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-370' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each event a flow step raises that no machine transition is triggered by.";
        attribute 'notes' : 'String' = "ADR-EMG-336. behavior.raised_event_unhandled, a warning at every tier, at authoredArchitecture.flows[i].steps[j].raises[k] with a remedy, for a behavior or catalog event that no transition of any machine, an imported one included, has as on; an unknown event is behavior.raises_unknown_event instead. A raises entry counts as a use of the event for behavior.event_unused. In rollout at warn in v0.22 (engineRollouts, ADR-EMG-095), enforce-new planned for v0.23. No machine: a stateless check of one flow step, with no mode or state; verified by TestARaisedEventNoTransitionHandlesIsAWarning and TestARaisedEventIsUsed. Proposed by the implementing agent; it needs the approval of a person. Approved by the repository owner on 2026-12-19, verbatim \"start form the bottom and release everythgin and use the new release as you go up and merge all pr and approve anything your recommedn\", then \"i will accept your recommendations\" and \"you can record teh approval in my name\", the owner's instruction to the supervising agent, which recommends approving REQ-EMG-368 to REQ-EMG-373 of pull request #77; the owner reviewed the diff of pull request #77 at 2a98af4480ebcf459571ba4d40e7c2c8ca7606ea (\"Yes, I've reviewed them\", the owner's answer to the supervising agent's question \"Merging needs a person to have reviewed each merged diff; AI reviews don't count. Have you reviewed the diffs of engine #77, #78 and #79, engineering-flow #92 and architecture-tool #1 to #9?\"); the commits after that head add only these records and regenerated files.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-371";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-371' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each machine transition whose event no flow step raises in a model with raised events.";
        attribute 'notes' : 'String' = "ADR-EMG-336. behavior.transition_unreached, a warning at every tier, at authoredArchitecture.machines[i].transitions[j].on with a remedy, only when a step of a local flow has a raises entry, so a model without raises is not asked. The raised events are those of every flow, an imported alias:: flow included; a transition without on and an imported alias:: machine are not asked. In rollout at warn in v0.22 (engineRollouts, ADR-EMG-095), enforce-new planned for v0.23. No machine: a stateless check of the transitions against the flows, with no mode or state; verified by TestATransitionNoStepRaisesTheEventOfIsAWarning and TestImportedFlowsRaiseButAreNotChecked. Proposed by the implementing agent; it needs the approval of a person. Approved by the repository owner on 2026-12-19, verbatim \"start form the bottom and release everythgin and use the new release as you go up and merge all pr and approve anything your recommedn\", then \"i will accept your recommendations\" and \"you can record teh approval in my name\", the owner's instruction to the supervising agent, which recommends approving REQ-EMG-368 to REQ-EMG-373 of pull request #77; the owner reviewed the diff of pull request #77 at 2a98af4480ebcf459571ba4d40e7c2c8ca7606ea (\"Yes, I've reviewed them\", the owner's answer to the supervising agent's question \"Merging needs a person to have reviewed each merged diff; AI reviews don't count. Have you reviewed the diffs of engine #77, #78 and #79, engineering-flow #92 and architecture-tool #1 to #9?\"); the commits after that head add only these records and regenerated files.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-372";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-372' {
        attribute 'text' : 'String' = "When go api call is received, the engineering model go shall give the replay of the machines along a path through a flow with the machine states before each step, the states after it and the transitions its raised events take.";
        attribute 'notes' : 'String' = "ADR-EMG-336. engmodel.ReplayFlow(bundle, flowID, path) and AuthoredArchitecture.ReplayFlow take the step IDs of the path in order: the first an entry of the flow when it has entries, each next one a way out (next) or an onError step of the one before. Every machine starts at its initial state; for each event a step raises, in order, each machine takes the first transition in model order from its current state whose on is the event. Guards are not evaluated, effects not applied: a move gives event, machine, transition, from, to and the unevaluated guard. Findings per step: event_unhandled (no transition of any machine is on the event), event_ignored (the machine has a transition on the event, none from its current state, so it stays) and transition_ambiguous (several from the state, the first taken); a machine with no transition on the event does not take part. An unknown flow, an empty path, an unknown step, a first step that is no entry and a step that does not follow the one before are errors. The bundle is read only and not composed. No machine: a stateless answer to one call, with no mode or state of its own; verified by TestReplayFlowMovesTheMachinesStepByStep, TestReplayFlowFollowsAnErrorStepAndWritesNothing, TestReplayFlowRefusesAPathTheFlowDoesNotHave and TestReplayFlowOfTheFacade. Proposed by the implementing agent; it needs the approval of a person. Approved by the repository owner on 2026-12-19, verbatim \"start form the bottom and release everythgin and use the new release as you go up and merge all pr and approve anything your recommedn\", then \"i will accept your recommendations\" and \"you can record teh approval in my name\", the owner's instruction to the supervising agent, which recommends approving REQ-EMG-368 to REQ-EMG-373 of pull request #77; the owner reviewed the diff of pull request #77 at 2a98af4480ebcf459571ba4d40e7c2c8ca7606ea (\"Yes, I've reviewed them\", the owner's answer to the supervising agent's question \"Merging needs a person to have reviewed each merged diff; AI reviews don't count. Have you reviewed the diffs of engine #77, #78 and #79, engineering-flow #92 and architecture-tool #1 to #9?\"); the commits after that head add only these records and regenerated files.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-373";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-373' {
        attribute 'text' : 'String' = "When go api call is received, the engineering model go shall give the path through a flow that the ways chosen at its forks take.";
        attribute 'notes' : 'String' = "ADR-EMG-336. engmodel.FlowPath(bundle, flowID, choices), AuthoredArchitecture.FlowPath and Flow.PathOf take FlowChoices {Start, Ways}: they start at Start, or at the one entry of the flow when Start is \"\", and follow each step by its one way out, or by the way Ways names for the step ID: the step a way leads to, the when of a way (trimmed, without case), FlowChoiceOtherwise (\"otherwise\") for the otherwise way, or an onError step; the path ends at a step without a way out. A fork without a choice, a choice that names no way of its step, a choice for a step the flow does not have, a start that is no entry, several entries without a start, an unknown flow and a path that comes back to a step are errors. No machine: a stateless answer to one call, with no mode or state; verified by TestFlowPathOfTheWaysChosenAtTheForks, TestFlowPathRefusesAnOpenOrUnknownChoice and TestFlowPathOfTheFacade. Proposed by the implementing agent; it needs the approval of a person. Approved by the repository owner on 2026-12-19, verbatim \"start form the bottom and release everythgin and use the new release as you go up and merge all pr and approve anything your recommedn\", then \"i will accept your recommendations\" and \"you can record teh approval in my name\", the owner's instruction to the supervising agent, which recommends approving REQ-EMG-368 to REQ-EMG-373 of pull request #77; the owner reviewed the diff of pull request #77 at 2a98af4480ebcf459571ba4d40e7c2c8ca7606ea (\"Yes, I've reviewed them\", the owner's answer to the supervising agent's question \"Merging needs a person to have reviewed each merged diff; AI reviews don't count. Have you reviewed the diffs of engine #77, #78 and #79, engineering-flow #92 and architecture-tool #1 to #9?\"); the commits after that head add only these records and regenerated files.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-374";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-374' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall read the datasheet records of the electronics document, the datasheet and other documents of each part and the source of each datasheet-derived value group of the part.";
        attribute 'notes' : 'String' = "ADR-EMG-337. electronics.datasheets are records {id (DS-*), kind (datasheet, errata, reference_manual, app_note, standard or tool_export), title, manufacturer, number, revision, date, url, file, sha256, covers, description} (ElectronicsModel.Datasheets, Datasheet, ElectronicsModel.Datasheet); id, kind, title, revision and a url or a file are required, url is http or https, file a model-relative path without a leading slash, a .. segment, a backslash or a colon, date YYYY-MM-DD, sha256 64 lowercase hexadecimal digits. A part has the optional datasheet and docs (DS-* IDs; Part.Datasheet, Part.Docs); a supply pin entry, thermal, regulator and i2c have the optional source (SupplyPin.Source, PartThermal.Source, PartRegulator.Source, I2CAddress.Source, a *ValueSource {Doc, Page, Label, Ref, Row, Quote, FromGraph, By, Agent, Verified {By, On}}): by (human, ai or tool) is required, page (the 1-based PDF page index) unless by is tool, and Part.SourceDoc gives the doc, else the part's datasheet. The fields are omitted from YAML and JSON when unset, so a part without them encodes as before. A datasheet, a docs entry or a source doc that names no datasheet record is electronics.reference_unknown (an error at every tier), and the DS-* IDs join the IDs of the model (model.duplicate_id). No machine: a stateless reading of one document, with no mode or state; verified by TestPartReadsItsDatasheetDocumentsAndSources, TestValueGroupsReadTheirSources, TestPartDatasheetSchemaRefusesABadDocumentOrSource, TestValueSourceSchemaRefusesAnIncompleteSource, TestPartDatasheetFieldsEncodeOnlyWhenSet, TestPartDatasheetFieldsEncodeWhenSet and TestAValueSourceNamesADatasheetRecord. Proposed by the implementing agent; it needs the approval of a person. Approved by the repository owner on 2026-12-19, verbatim \"start form the bottom and release everythgin and use the new release as you go up and merge all pr and approve anything your recommedn\", then \"i will accept your recommendations\" and \"you can record teh approval in my name\", the owner's instruction to the supervising agent, which recommends approving REQ-EMG-374 to REQ-EMG-381 of pull request #78; the owner reviewed the diff of pull request #78 at 7bfdf18c44ed370fcb8b8c924c9f79b6e17ce2ba (\"Yes, I've reviewed them\", the owner's answer to the supervising agent's question \"Merging needs a person to have reviewed each merged diff; AI reviews don't count. Have you reviewed the diffs of engine #77, #78 and #79, engineering-flow #92 and architecture-tool #1 to #9?\"); the commits after that head add only these records and regenerated files.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-375";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-375' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each part without a datasheet that has a supply pin, thermal or regulator value group whose source names no document.";
        attribute 'notes' : 'String' = "ADR-EMG-337. electronics.datasheet_missing, a warning at every tier, at electronics.parts[i] with a remedy, once per part, naming the groups (supplyPins[j], thermal, regulator) without a source or with a source without doc; a group whose source names a doc needs no datasheet, and i2c alone does not ask for one. In rollout at warn in v0.22 (engineRollouts, ADR-EMG-095): through Bundle a finding is a warning with maturity warn; enforce-new planned for v0.23. No machine: a stateless check of one part, with no mode or state; verified by TestAPartWithLimitsButNoDatasheetIsAWarning and TestDatasheetRulesAreAtWarnThroughBundle. Proposed by the implementing agent; it needs the approval of a person. Approved by the repository owner on 2026-12-19, verbatim \"start form the bottom and release everythgin and use the new release as you go up and merge all pr and approve anything your recommedn\", then \"i will accept your recommendations\" and \"you can record teh approval in my name\", the owner's instruction to the supervising agent, which recommends approving REQ-EMG-374 to REQ-EMG-381 of pull request #78; the owner reviewed the diff of pull request #78 at 7bfdf18c44ed370fcb8b8c924c9f79b6e17ce2ba (\"Yes, I've reviewed them\", the owner's answer to the supervising agent's question \"Merging needs a person to have reviewed each merged diff; AI reviews don't count. Have you reviewed the diffs of engine #77, #78 and #79, engineering-flow #92 and architecture-tool #1 to #9?\"); the commits after that head add only these records and regenerated files.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-376";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-376' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each datasheet-derived value group of a part with a datasheet that states no source.";
        attribute 'notes' : 'String' = "ADR-EMG-337. electronics.value_unsourced, a warning at every tier, at electronics.parts[i].supplyPins[j], .thermal, .regulator or .i2c with a remedy, only for a part with a datasheet, so a model that names no datasheet is not asked. In rollout at warn in v0.22 (engineRollouts, ADR-EMG-095), enforce-new planned for v0.23. No machine: a stateless check of one part, with no mode or state; verified by TestAValueOfAPartWithADatasheetNeedsASource and TestDatasheetRulesAreAtWarnThroughBundle. Proposed by the implementing agent; it needs the approval of a person. Approved by the repository owner on 2026-12-19, verbatim \"start form the bottom and release everythgin and use the new release as you go up and merge all pr and approve anything your recommedn\", then \"i will accept your recommendations\" and \"you can record teh approval in my name\", the owner's instruction to the supervising agent, which recommends approving REQ-EMG-374 to REQ-EMG-381 of pull request #78; the owner reviewed the diff of pull request #78 at 7bfdf18c44ed370fcb8b8c924c9f79b6e17ce2ba (\"Yes, I've reviewed them\", the owner's answer to the supervising agent's question \"Merging needs a person to have reviewed each merged diff; AI reviews don't count. Have you reviewed the diffs of engine #77, #78 and #79, engineering-flow #92 and architecture-tool #1 to #9?\"); the commits after that head add only these records and regenerated files.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-377";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-377' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each part whose part number its datasheet does not cover and each schematic symbol whose datasheet differs from the datasheet of the part with its part number.";
        attribute 'notes' : 'String' = "ADR-EMG-337. electronics.datasheet_mismatch, a warning at every tier with a remedy: in the model, at electronics.parts[i].datasheet, a part whose datasheet record lists covers that its mpn matches none of (Datasheet.CoversMPN: compared without case, * any run of characters, a slash too, ? one character; a record without covers covers every MPN); in KiCad, at the symbol, where the KiCad checks read the schematic, a symbol whose MPN is the mpn of its part (the part its EM_PART names, else the part with that mpn, compared without case) and whose Datasheet property, trimmed, is not empty or ~ and names neither the url nor the file of the part's datasheet record: a value with :// compares with the url as written, a path with the file as a cleaned path, the KiCad value from the project folder (the folder of the board's root schematic, also for ${KIPRJMOD}) and the file from the folder of engmod.yml. A part without datasheet and a symbol without MPN or Datasheet are not asked. In rollout at warn in v0.22 (engineRollouts, ADR-EMG-095), enforce-new planned for v0.23. No machine: a stateless comparison, with no mode or state; verified by TestAPartOutsideItsDatasheetCoversIsAWarning, TestASymbolDatasheetOtherThanItsPartsIsAWarning, TestASymbolWithoutEMPartIsMatchedByItsMPN, TestASymbolDatasheetOfItsPartOrNoneIsNoFinding, TestALocalDatasheetComparesAsAPath and TestDatasheetRulesAreAtWarnThroughBundle. Proposed by the implementing agent; it needs the approval of a person. Approved by the repository owner on 2026-12-19, verbatim \"start form the bottom and release everythgin and use the new release as you go up and merge all pr and approve anything your recommedn\", then \"i will accept your recommendations\" and \"you can record teh approval in my name\", the owner's instruction to the supervising agent, which recommends approving REQ-EMG-374 to REQ-EMG-381 of pull request #78; the owner reviewed the diff of pull request #78 at 7bfdf18c44ed370fcb8b8c924c9f79b6e17ce2ba (\"Yes, I've reviewed them\", the owner's answer to the supervising agent's question \"Merging needs a person to have reviewed each merged diff; AI reviews don't count. Have you reviewed the diffs of engine #77, #78 and #79, engineering-flow #92 and architecture-tool #1 to #9?\"); the commits after that head add only these records and regenerated files.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-378";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-378' {
        attribute 'text' : 'String' = "When go api call is received, the engineering model go shall give each datasheet-derived value group of each part with its source, the datasheet record the source names and the evidence of the source.";
        attribute 'notes' : 'String' = "ADR-EMG-337. engmodel.PartValueSources(bundle), ElectronicsModel.PartValueSources and Part.ValueSources give a PartValueSource per value group in model order (each supply pin entry, then thermal, regulator and i2c): Part, Path (electronics.parts[i].supplyPins[j] and so on; Part.ValueSources gives the path below the part and no record), Group, Pin (of a supply pin), Source, Doc (the source's doc, else the part's datasheet), Datasheet (the record of Doc, nil when the model lacks it) and Evidence (ValueSource.Evidence: verified for a tool's source or one a person verified, unverified for a person's or an AI agent's source nobody verified, assumed for no source). A part without value groups gives none. They read the model only. No machine: a stateless answer to one call, with no mode or state; verified by TestPartValueSourcesListEachGroupWithItsSource and TestPartValueSourcesOfTheFacade. Proposed by the implementing agent; it needs the approval of a person. Approved by the repository owner on 2026-12-19, verbatim \"start form the bottom and release everythgin and use the new release as you go up and merge all pr and approve anything your recommedn\", then \"i will accept your recommendations\" and \"you can record teh approval in my name\", the owner's instruction to the supervising agent, which recommends approving REQ-EMG-374 to REQ-EMG-381 of pull request #78; the owner reviewed the diff of pull request #78 at 7bfdf18c44ed370fcb8b8c924c9f79b6e17ce2ba (\"Yes, I've reviewed them\", the owner's answer to the supervising agent's question \"Merging needs a person to have reviewed each merged diff; AI reviews don't count. Have you reviewed the diffs of engine #77, #78 and #79, engineering-flow #92 and architecture-tool #1 to #9?\"); the commits after that head add only these records and regenerated files.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-379";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-379' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each datasheet value source that an AI agent extracted from the text of a page without a quote of the row.";
        attribute 'notes' : 'String' = "ADR-EMG-337. electronics.source_quote_missing, a warning at every tier, at electronics.parts[i].<group>.source.quote with a remedy, for a source with by: ai, not fromGraph: true, whose quote is empty or blank; a source by human or tool and a value read off a graph need none. Whether the quote is on the page of the pinned PDF is planned with the check of the pinned file (ADR-EMG-337). In rollout at warn in v0.22 (engineRollouts, ADR-EMG-095), enforce-new planned for v0.23. No machine: a stateless check of one source, with no mode or state; verified by TestAnAIExtractedValueNeedsItsQuote and TestDatasheetRulesAreAtWarnThroughBundle. Proposed by the implementing agent; it needs the approval of a person. Approved by the repository owner on 2026-12-19, verbatim \"start form the bottom and release everythgin and use the new release as you go up and merge all pr and approve anything your recommedn\", then \"i will accept your recommendations\" and \"you can record teh approval in my name\", the owner's instruction to the supervising agent, which recommends approving REQ-EMG-374 to REQ-EMG-381 of pull request #78; the owner reviewed the diff of pull request #78 at 7bfdf18c44ed370fcb8b8c924c9f79b6e17ce2ba (\"Yes, I've reviewed them\", the owner's answer to the supervising agent's question \"Merging needs a person to have reviewed each merged diff; AI reviews don't count. Have you reviewed the diffs of engine #77, #78 and #79, engineering-flow #92 and architecture-tool #1 to #9?\"); the commits after that head add only these records and regenerated files.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-380";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-380' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each datasheet value source that an agent, a bot or a tool is recorded to have verified.";
        attribute 'notes' : 'String' = "ADR-EMG-337. electronics.source_verified_not_person, an error at every tier, at electronics.parts[i].<group>.source.verified.by with a remedy: a verified.by that AcceptanceRefs.NotPerson names (an AI model id, a provider/model id, a bot account, an engineering-flow agent, an ACT-* actor of kind agent or system or with an agent or model word), the actor rules of acceptance.actor_not_person; it fires only on the new verified field, so it is an opt-in code without a rollout. No machine: a stateless check of one source, with no mode or state; verified by TestOnlyAPersonVerifiesAValue. The refusal of model patch to write a verification was part of this requirement and is now REQ-EMG-381 (split by the supervising agent on 2026-12-19: one shall per requirement, ears.multiple_shall). Proposed by the implementing agent; it needs the approval of a person. Approved by the repository owner on 2026-12-19, verbatim \"start form the bottom and release everythgin and use the new release as you go up and merge all pr and approve anything your recommedn\", then \"i will accept your recommendations\" and \"you can record teh approval in my name\", the owner's instruction to the supervising agent, which recommends approving REQ-EMG-374 to REQ-EMG-381 of pull request #78; the owner reviewed the diff of pull request #78 at 7bfdf18c44ed370fcb8b8c924c9f79b6e17ce2ba (\"Yes, I've reviewed them\", the owner's answer to the supervising agent's question \"Merging needs a person to have reviewed each merged diff; AI reviews don't count. Have you reviewed the diffs of engine #77, #78 and #79, engineering-flow #92 and architecture-tool #1 to #9?\"); the commits after that head add only these records and regenerated files.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-381";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-381' {
        attribute 'text' : 'String' = "While mcp server is enabled, when mcp tool call is received, the engineering model go shall refuse each model entity edit that records the verification of a datasheet value.";
        attribute 'notes' : 'String' = "ADR-EMG-337. Split from REQ-EMG-380 by the supervising agent on 2026-12-19 (one shall per requirement, ears.multiple_shall), in the pattern of REQ-EMG-242. model.patch refuses a set, append or remove whose path has a verified segment or whose value carries a verified key at any depth (verificationWriteProblem), whatever the entity, and writes nothing; an unset is allowed, as it withdraws the claim. No machine: a stateless check of one request, with no mode or state; verified by TestModelPatchNeverRecordsAVerification. Proposed by the implementing agent; it needs the approval of a person. Approved by the repository owner on 2026-12-19, verbatim \"start form the bottom and release everythgin and use the new release as you go up and merge all pr and approve anything your recommedn\", then \"i will accept your recommendations\" and \"you can record teh approval in my name\", the owner's instruction to the supervising agent, which recommends approving REQ-EMG-374 to REQ-EMG-381 of pull request #78; the owner reviewed the diff of pull request #78 at 7bfdf18c44ed370fcb8b8c924c9f79b6e17ce2ba (\"Yes, I've reviewed them\", the owner's answer to the supervising agent's question \"Merging needs a person to have reviewed each merged diff; AI reviews don't count. Have you reviewed the diffs of engine #77, #78 and #79, engineering-flow #92 and architecture-tool #1 to #9?\"); the commits after that head add only these records and regenerated files.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-390";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-390' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall read the qualification document with its certification bases, environment profiles and their conditions, qualification items and their runs, deltas and sensitivity rows, and report each reference of the document that names no record of a kind its field takes.";
        attribute 'notes' : 'String' = "ADR-EMG-338. documents.qualification (QualificationDocument, Bundle.Qualification) holds ladders, bases (CB-*), profiles (ENV-*), items (QI-*), deltas (DELTA-*) and sensitivity (SENS-*), each with #RecordCore; the IDs join the IDs of the model (model.duplicate_id) and the entity index, and the conditions of a profile stay fields of it (ENV-X/ID). The example is a valid model at its tier (no error), whose findings are the warnings of the rules in rollout. The schema requires by on a run, deviation on a passed_with_deviation run, a toolResult only on a tool run, degC for a temperature, sha256:<64 hex> for a manifest and the record prefixes, and refuses the derived state suspect. qualification.reference_unknown (an error at every tier, opt-in on the new document) at the field: a basis product (HW-*), obligation (OBL-*), derating and partsPolicy.decision (DEC-*), standards[].standard and safety.standard (STD-*), standards[].profile (ENV-*) and baseline.firmware[].unit (FU-*); a profile basis (CB-*) and appliesTo (HW-*, BRD-*, HWIF-*); a condition requirements, decision, clauses (STD-ID/CLAUSE of a standard of the model) and ports (an HWIF-* with external: true); an item condition (ENV-ID/CONDITION-ID), requirements, clause, board, port, similarTo and the item, boards and firmware units of each run configuration; a delta configuration and dispositions[].item. An alias::ID is left to the composition. engmodel.QualificationDiagnostics reports the findings of the document. No machine: a stateless reading and check of one document, with no mode or state; verified by TestTheQualificationDocumentReadsBack, TestTheQualificationSchemaRefusesBadRecords, TestQualificationReferencesResolve and TestQualificationMatrixOfTheFacade. Proposed by the implementing agent; it needs the approval of a person. Approved by the repository owner on 2026-12-19, verbatim \"start form the bottom and release everythgin and use the new release as you go up and merge all pr and approve anything your recommedn\", then \"i will accept your recommendations\" and \"you can record teh approval in my name\", the owner's instruction to the supervising agent, which recommends approving REQ-EMG-390 to REQ-EMG-400 of pull request #79; the owner reviewed the diff of pull request #79 at 90082f423b52d1f27abda395d6c555eac784d294 (\"Yes, I've reviewed them\", the owner's answer to the supervising agent's question \"Merging needs a person to have reviewed each merged diff; AI reviews don't count. Have you reviewed the diffs of engine #77, #78 and #79, engineering-flow #92 and architecture-tool #1 to #9?\"); the commits after that head add only these records and regenerated files.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-391";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-391' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall read the operating temperature range, the qualification and the export determination of each part, the cold ambient and internal rise of each board, the external mark of each hardware interface and the sensitivity family of each standard clause.";
        attribute 'notes' : 'String' = "ADR-EMG-338. A part has tempRangeC {param tamb, tj or tcase, min, max, source, minSource, maxSource} (PartTempRange.BoundSource gives the source of a bound: its own, else source), qualification {grade commercial, industrial, extended, automotive, military, space or uprated, standard, screening, approval {status preferred, approved, restricted, nonstandard, prohibited or pending, list, decision}, channel manufacturer, authorised, franchised or broker, finish} and export {jurisdiction, class, basis vendor or trade_compliance, ref}; its export class satisfies electronics.part_incomplete in place of exportClass, and an approval decision that names no decision is electronics.reference_unknown. A board has ambientMinC and internalRiseC (>= 0); a hardware interface external; a standard clause family, which an item without a family takes. The fields are omitted from YAML and JSON when unset. A tempRangeC moves onto the datasheet operating values of ADR-EMG-337 once they exist. No machine: a stateless reading of one document, with no mode or state; verified by TestTheQualificationDocumentReadsBack, TestTheQualificationSchemaRefusesBadRecords and TestAnItemTakesTheFamilyOfItsClause. Proposed by the implementing agent; it needs the approval of a person. Approved by the repository owner on 2026-12-19, verbatim \"start form the bottom and release everythgin and use the new release as you go up and merge all pr and approve anything your recommedn\", then \"i will accept your recommendations\" and \"you can record teh approval in my name\", the owner's instruction to the supervising agent, which recommends approving REQ-EMG-390 to REQ-EMG-400 of pull request #79; the owner reviewed the diff of pull request #79 at 90082f423b52d1f27abda395d6c555eac784d294 (\"Yes, I've reviewed them\", the owner's answer to the supervising agent's question \"Merging needs a person to have reviewed each merged diff; AI reviews don't count. Have you reviewed the diffs of engine #77, #78 and #79, engineering-flow #92 and architecture-tool #1 to #9?\"); the commits after that head add only these records and regenerated files.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-392";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-392' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each part whose operating temperature range does not cover the operating temperature that the profiles of a certification basis ask for, with the derived temperature envelope of the parts.";
        attribute 'notes' : 'String' = "ADR-EMG-338. qualification.part_temperature_outside_environment at electronics.parts[i].tempRangeC, once per part and basis, with a remedy: the applicable temperature conditions of phase operation or without a phase of the profiles of the basis give the low end (the lowest min) and the high end (the highest max, plus the largest internalRiseC of the boards), each with the conditions that set it; a part whose min is above the low end or whose max is below the high end is reported, naming its range, parameter and sources, the ends it misses and the derived envelope of the parts: the range every part with a tempRangeC covers and the parts that limit each end. A storage condition is not compared. In rollout at warn in v0.22 (engineRollouts, ADR-EMG-095) with tier row WWWEE, enforce-new planned for v0.23. No machine: a stateless check, with no mode or state; verified by TestPartTemperatureAgainstTheOperatingProfile and TestTheQualificationExampleReportsEachCheck. Proposed by the implementing agent; it needs the approval of a person. Approved by the repository owner on 2026-12-19, verbatim \"start form the bottom and release everythgin and use the new release as you go up and merge all pr and approve anything your recommedn\", then \"i will accept your recommendations\" and \"you can record teh approval in my name\", the owner's instruction to the supervising agent, which recommends approving REQ-EMG-390 to REQ-EMG-400 of pull request #79; the owner reviewed the diff of pull request #79 at 90082f423b52d1f27abda395d6c555eac784d294 (\"Yes, I've reviewed them\", the owner's answer to the supervising agent's question \"Merging needs a person to have reviewed each merged diff; AI reviews don't count. Have you reviewed the diffs of engine #77, #78 and #79, engineering-flow #92 and architecture-tool #1 to #9?\"); the commits after that head add only these records and regenerated files.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-393";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-393' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each qualification item whose last result is on a configuration that changed in the scope of the item since it ran and that no delta accepted by a person carries over.";
        attribute 'notes' : 'String' = "ADR-EMG-338. A run is current when nothing in the scope of its item changed: with no board, the product revision, the firmware version of each unit and the enclosure against the baseline of the basis, and every board of the configuration; with a board, that board only; a board changes when its revision differs from the board's revision or the manifest it pins differs from the sha256 (model.ReleaseManifestDigest) of the manifest.json of the board's release folder now, which must stay inside the model folder, be a regular file and be at most 16 MiB (none without a release or a readable manifest). The item takes the status of its last current run, carried over when only something outside its scope changed; without one, a delta whose acceptedBy is complete and names a person, with the disposition unaffected, analysis or similarity for the item and a configuration current in its scope (or none), carries its last result over; else the item is suspect; an item without a result is planned. qualification.item_suspect at qualification.items[i], naming each change, with a remedy; suspect is reported, never written. In rollout at warn in v0.22 with tier row WWWEE, enforce-new planned for v0.23. No machine: a stateless comparison of configurations, with no mode or state; verified by TestAnItemIsSuspectWhenItsConfigurationChanged, TestAnAcceptedDeltaCarriesAResultOver and TestReleaseManifestDigest. Proposed by the implementing agent; it needs the approval of a person. Approved by the repository owner on 2026-12-19, verbatim \"start form the bottom and release everythgin and use the new release as you go up and merge all pr and approve anything your recommedn\", then \"i will accept your recommendations\" and \"you can record teh approval in my name\", the owner's instruction to the supervising agent, which recommends approving REQ-EMG-390 to REQ-EMG-400 of pull request #79; the owner reviewed the diff of pull request #79 at 90082f423b52d1f27abda395d6c555eac784d294 (\"Yes, I've reviewed them\", the owner's answer to the supervising agent's question \"Merging needs a person to have reviewed each merged diff; AI reviews don't count. Have you reviewed the diffs of engine #77, #78 and #79, engineering-flow #92 and architecture-tool #1 to #9?\"); the commits after that head add only these records and regenerated files.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-394";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-394' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each requirement under the qualification document with the verification method test or analysis that no qualification item passing or suspect on the current configuration settles.";
        attribute 'notes' : 'String' = "ADR-EMG-338. qualification.requirement_unqualified at requirements[i] with a remedy: a requirement that an applicable condition or an item names, whose verificationMethods include test or analysis, none of whose items has the state passed or passed_with_deviation and none of which is suspect (a suspect item is qualification.item_suspect, so a requirement that was qualified is not reported twice); the message names each item with its state, or says that no item names it. In rollout at warn in v0.22 with tier row WWWEE, enforce-new planned for v0.23. No machine: a stateless check, with no mode or state; verified by TestARequirementWithNoPassingItemIsUnqualified, TestARequirementWithPlannedItemsIsUnqualified and TestTheQualificationExampleReportsEachCheck. Proposed by the implementing agent; it needs the approval of a person. Approved by the repository owner on 2026-12-19, verbatim \"start form the bottom and release everythgin and use the new release as you go up and merge all pr and approve anything your recommedn\", then \"i will accept your recommendations\" and \"you can record teh approval in my name\", the owner's instruction to the supervising agent, which recommends approving REQ-EMG-390 to REQ-EMG-400 of pull request #79; the owner reviewed the diff of pull request #79 at 90082f423b52d1f27abda395d6c555eac784d294 (\"Yes, I've reviewed them\", the owner's answer to the supervising agent's question \"Merging needs a person to have reviewed each merged diff; AI reviews don't count. Have you reviewed the diffs of engine #77, #78 and #79, engineering-flow #92 and architecture-tool #1 to #9?\"); the commits after that head add only these records and regenerated files.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-395";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-395' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each applicable profile condition that no qualification item covers and each condition tailored out without a reason.";
        attribute 'notes' : 'String' = "ADR-EMG-338. qualification.condition_uncovered with a remedy: at qualification.profiles[i].conditions[j], a condition without applicable: false that no item names in its condition; at .reason, a condition with applicable: false and no reason. In rollout at warn in v0.22 with tier row WWWEE, enforce-new planned for v0.23. No machine: a stateless check, with no mode or state; verified by TestAConditionNeitherCoveredNorTailoredOut. Proposed by the implementing agent; it needs the approval of a person. Approved by the repository owner on 2026-12-19, verbatim \"start form the bottom and release everythgin and use the new release as you go up and merge all pr and approve anything your recommedn\", then \"i will accept your recommendations\" and \"you can record teh approval in my name\", the owner's instruction to the supervising agent, which recommends approving REQ-EMG-390 to REQ-EMG-400 of pull request #79; the owner reviewed the diff of pull request #79 at 90082f423b52d1f27abda395d6c555eac784d294 (\"Yes, I've reviewed them\", the owner's answer to the supervising agent's question \"Merging needs a person to have reviewed each merged diff; AI reviews don't count. Have you reviewed the diffs of engine #77, #78 and #79, engineering-flow #92 and architecture-tool #1 to #9?\"); the commits after that head add only these records and regenerated files.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-396";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-396' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report, for each certification basis, each part that is not approved against its parts policy and each part from a broker that the policy does not allow or no decision approves.";
        attribute 'notes' : 'String' = "ADR-EMG-338. qualification.part_not_approved at electronics.parts[i].qualification.approval: an approval prohibited or pending, nonstandard without a decision, or none when the basis has a partsPolicy; qualification.part_source_unauthorised at electronics.parts[i].qualification.channel: the channel broker when the parts policy does not have brokerAllowed: true, or when the approval names no decision; each with the basis and a remedy. In rollout at warn in v0.22 with tier row WWWEE, enforce-new planned for v0.23. No machine: a stateless check, with no mode or state; verified by TestAPartNotApprovedOrFromAnUnauthorisedSource. Proposed by the implementing agent; it needs the approval of a person. Approved by the repository owner on 2026-12-19, verbatim \"start form the bottom and release everythgin and use the new release as you go up and merge all pr and approve anything your recommedn\", then \"i will accept your recommendations\" and \"you can record teh approval in my name\", the owner's instruction to the supervising agent, which recommends approving REQ-EMG-390 to REQ-EMG-400 of pull request #79; the owner reviewed the diff of pull request #79 at 90082f423b52d1f27abda395d6c555eac784d294 (\"Yes, I've reviewed them\", the owner's answer to the supervising agent's question \"Merging needs a person to have reviewed each merged diff; AI reviews don't count. Have you reviewed the diffs of engine #77, #78 and #79, engineering-flow #92 and architecture-tool #1 to #9?\"); the commits after that head add only these records and regenerated files.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-397";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-397' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each qualification record, piece of evidence or level reference that the model holds above its own information class or with a class the ladder of the organisation does not list.";
        attribute 'notes' : 'String' = "ADR-EMG-338. qualification.evidence_class_exceeds_model, an error at every tier, in rollout at warn in v0.22 (enforce-new planned for v0.23), with a remedy: with qualification.ladders.infoClass and the class of the line \"Information class: <level>\" of the DEC-INFO-CLASS decision, at the infoClass of a basis, profile, item, delta or sensitivity row, and at a piece of evidence of a run or a level reference that has an extRef or a path, whose infoClass.level is above the class of the model on the ladder, or not on it; an xref alone is existence only and is never reported. Without the ladder or the line nothing is compared. No machine: a stateless check, with no mode or state; verified by TestEvidenceAboveTheModelClass. Proposed by the implementing agent; it needs the approval of a person. Approved by the repository owner on 2026-12-19, verbatim \"start form the bottom and release everythgin and use the new release as you go up and merge all pr and approve anything your recommedn\", then \"i will accept your recommendations\" and \"you can record teh approval in my name\", the owner's instruction to the supervising agent, which recommends approving REQ-EMG-390 to REQ-EMG-400 of pull request #79; the owner reviewed the diff of pull request #79 at 90082f423b52d1f27abda395d6c555eac784d294 (\"Yes, I've reviewed them\", the owner's answer to the supervising agent's question \"Merging needs a person to have reviewed each merged diff; AI reviews don't count. Have you reviewed the diffs of engine #77, #78 and #79, engineering-flow #92 and architecture-tool #1 to #9?\"); the commits after that head add only these records and regenerated files.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-398";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-398' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each part whose export class is above the export class of the product of a certification basis and, at tier product or operational, each product or part whose export class is still pending.";
        attribute 'notes' : 'String' = "ADR-EMG-338. qualification.export_class_exceeds_product at electronics.parts[i] (tier row WWWEE): with qualification.ladders.exportClass, a part whose export.class (else exportClass) is above the export.class of the basis, both on the ladder; qualification.export_pending, a warning at tier product and operational, at qualification.bases[i].export for a basis without an export class or with pending or not-set, and at electronics.parts[i] for a part whose class is pending or not-set; each with a remedy. The engine never determines an export class: trade compliance does. Both in rollout at warn in v0.22, enforce-new planned for v0.23. No machine: a stateless check, with no mode or state; verified by TestAPartExportClassAgainstTheProduct. Proposed by the implementing agent; it needs the approval of a person. Approved by the repository owner on 2026-12-19, verbatim \"start form the bottom and release everythgin and use the new release as you go up and merge all pr and approve anything your recommedn\", then \"i will accept your recommendations\" and \"you can record teh approval in my name\", the owner's instruction to the supervising agent, which recommends approving REQ-EMG-390 to REQ-EMG-400 of pull request #79; the owner reviewed the diff of pull request #79 at 90082f423b52d1f27abda395d6c555eac784d294 (\"Yes, I've reviewed them\", the owner's answer to the supervising agent's question \"Merging needs a person to have reviewed each merged diff; AI reviews don't count. Have you reviewed the diffs of engine #77, #78 and #79, engineering-flow #92 and architecture-tool #1 to #9?\"); the commits after that head add only these records and regenerated files.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-399";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-399' {
        attribute 'text' : 'String' = "When model check is requested, the engineering model go shall report each qualification run that records a passed, passed with deviation or failed result without the complete acceptance of a person.";
        attribute 'notes' : 'String' = "ADR-EMG-338. qualification.result_unaccepted, an error at every tier (opt-in on the new document, no rollout), at qualification.items[i].runs[k].acceptedBy with a remedy, for a run with the status passed, passed_with_deviation or failed whose acceptedBy is missing or lacks actor, date, statement or decisionRef, or independence; an acceptedBy of a run, a delta or a sensitivity row whose actor names an AI model, a bot or an agent is acceptance.actor_not_person, and one that does not resolve model.invalid_acceptance (the rules of #AcceptanceRecord). A claimed or planned run needs none: claimed is what an agent writes. No tool of the engine writes acceptedBy. No machine: a stateless check, with no mode or state; verified by TestAResultNeedsTheAcceptanceOfAPerson and TestTheQualificationExampleReportsEachCheck. Proposed by the implementing agent; it needs the approval of a person. Approved by the repository owner on 2026-12-19, verbatim \"start form the bottom and release everythgin and use the new release as you go up and merge all pr and approve anything your recommedn\", then \"i will accept your recommendations\" and \"you can record teh approval in my name\", the owner's instruction to the supervising agent, which recommends approving REQ-EMG-390 to REQ-EMG-400 of pull request #79; the owner reviewed the diff of pull request #79 at 90082f423b52d1f27abda395d6c555eac784d294 (\"Yes, I've reviewed them\", the owner's answer to the supervising agent's question \"Merging needs a person to have reviewed each merged diff; AI reviews don't count. Have you reviewed the diffs of engine #77, #78 and #79, engineering-flow #92 and architecture-tool #1 to #9?\"); the commits after that head add only these records and regenerated files.";
    }

    @EngineeringElement {
        sourceId = "REQ-EMG-400";
        conceptKind = "requirement_definition";
    }
    requirement def 'REQ-EMG-400' {
        attribute 'text' : 'String' = "When go api call is received, the engineering model go shall give the qualification matrix of a model with each qualification item, its runs, its state on the current configuration, what changed since a suspect result, the dispositions the accepted sensitivity rows propose and the derived temperature envelope of each certification basis.";
        attribute 'notes' : 'String' = "ADR-EMG-338. engmodel.BuildQualificationMatrix(bundle) (validate.BuildQualificationMatrix) gives QualificationMatrix {Rows, Envelopes}: a row per item in model order {Item, Path, Basis, Product, Condition, Clause (the first clause of its condition when it names none), Requirements, Method, Board, Port, Family (its own, else its clause's), State, CarriedOver, CarriedBy, Changes [{Kind product_revision, board_revision, firmware or enclosure, Text}], Proposals [{Sensitivity, Change, Qualifier, Disposition}] from the sensitivity rows accepted by a person whose change kind is among the changes and whose family is the item's, Runs [{Path, Status, By, Date, Configuration, Current, Changes, Evidence [{What, Ref (system:kind:ref@version, a path or xref:env/id), Pinned, Restricted}], ToolResult, AcceptedBy}]} and an envelope per basis (REQ-EMG-392). It reads the model and the release manifests, nothing else; a bundle without the document has an empty matrix. No machine: a stateless answer to one call, with no mode or state; verified by TestTheQualificationMatrix and TestQualificationMatrixOfTheFacade. Proposed by the implementing agent; it needs the approval of a person. Approved by the repository owner on 2026-12-19, verbatim \"start form the bottom and release everythgin and use the new release as you go up and merge all pr and approve anything your recommedn\", then \"i will accept your recommendations\" and \"you can record teh approval in my name\", the owner's instruction to the supervising agent, which recommends approving REQ-EMG-390 to REQ-EMG-400 of pull request #79; the owner reviewed the diff of pull request #79 at 90082f423b52d1f27abda395d6c555eac784d294 (\"Yes, I've reviewed them\", the owner's answer to the supervising agent's question \"Merging needs a person to have reviewed each merged diff; AI reviews don't count. Have you reviewed the diffs of engine #77, #78 and #79, engineering-flow #92 and architecture-tool #1 to #9?\"); the commits after that head add only these records and regenerated files.";
    }

    @EngineeringElement {
        sourceId = "RISK-AI-DECIDES";
        conceptKind = "engineering_extension";
    }
    attribute 'RISK-AI-DECIDES';

    @EngineeringElement {
        sourceId = "RISK-MCP-PATH-ESCAPE";
        conceptKind = "engineering_extension";
    }
    attribute 'RISK-MCP-PATH-ESCAPE';

    @EngineeringElement {
        sourceId = "RISK-STALE-ARTIFACTS";
        conceptKind = "engineering_extension";
    }
    attribute 'RISK-STALE-ARTIFACTS';

    @EngineeringElement {
        sourceId = "RISK-TRACEABILITY-DRIFT";
        conceptKind = "engineering_extension";
    }
    attribute 'RISK-TRACEABILITY-DRIFT';

    @EngineeringElement {
        sourceId = "SM-ARTIFACT-FRESHNESS";
        conceptKind = "state_definition";
    }
    state def 'SM-ARTIFACT-FRESHNESS' {
        doc /* Whether the generated artifacts are aligned with the current authored model and code evidence. Any model update makes them stale and a successful generation cycle makes them fresh again. Implemented by FU-CLI-ORCHESTRATION. */
        attribute validated : Boolean := true;
        entry;
        then 'STATE-ARTIFACTS-FRESH';
        state 'STATE-ARTIFACTS-FRESH';
        @EngineeringElement about 'STATE-ARTIFACTS-FRESH' {
            sourceId = "STATE-ARTIFACTS-FRESH";
            conceptKind = "state_usage";
        }
        state 'STATE-ARTIFACTS-REGENERATING';
        @EngineeringElement about 'STATE-ARTIFACTS-REGENERATING' {
            sourceId = "STATE-ARTIFACTS-REGENERATING";
            conceptKind = "state_usage";
        }
        state 'STATE-ARTIFACTS-STALE';
        @EngineeringElement about 'STATE-ARTIFACTS-STALE' {
            sourceId = "STATE-ARTIFACTS-STALE";
            conceptKind = "state_usage";
        }
        transition 'TR-ARTIFACTS-GENERATION-BLOCKED'
            first 'STATE-ARTIFACTS-REGENERATING'
            accept 'on-EVT-VALIDATION-FAILED' :> 'EVT-VALIDATION-FAILED'
            do assign validated := false
            then 'STATE-ARTIFACTS-STALE' {
                doc /* A failed validation stops the generation run, so the artifacts stay stale. */
            }
        @EngineeringRelationship about 'TR-ARTIFACTS-GENERATION-BLOCKED' {
            sourceId = "TR-ARTIFACTS-GENERATION-BLOCKED";
            conceptKind = "transition";
            relationshipKind = "machine_transition";
        }
        transition 'TR-ARTIFACTS-GENERATION-RUN'
            first 'STATE-ARTIFACTS-STALE'
            accept 'on-EVT-GENERATION-RUN-REQUESTED' :> 'EVT-GENERATION-RUN-REQUESTED'
            then 'STATE-ARTIFACTS-REGENERATING' {
                doc /* A generation run is requested for the stale artifacts. */
            }
        @EngineeringRelationship about 'TR-ARTIFACTS-GENERATION-RUN' {
            sourceId = "TR-ARTIFACTS-GENERATION-RUN";
            conceptKind = "transition";
            relationshipKind = "machine_transition";
        }
        transition 'TR-ARTIFACTS-GO-STALE'
            first 'STATE-ARTIFACTS-FRESH'
            accept 'on-EVT-MODEL-UPDATED' :> 'EVT-MODEL-UPDATED'
            do assign validated := false
            then 'STATE-ARTIFACTS-STALE' {
                doc /* Any model update can invalidate freshness and triggers regeneration; the changed model has not been validated yet. */
            }
        @EngineeringRelationship about 'TR-ARTIFACTS-GO-STALE' {
            sourceId = "TR-ARTIFACTS-GO-STALE";
            conceptKind = "transition";
            relationshipKind = "machine_transition";
        }
        transition 'TR-ARTIFACTS-REGENERATED'
            first 'STATE-ARTIFACTS-REGENERATING'
            accept 'on-EVT-ARTIFACT-GENERATED' :> 'EVT-ARTIFACT-GENERATED'
            if validated
            then 'STATE-ARTIFACTS-FRESH' {
                doc /* Fresh state is reached after a successful generation cycle, only once validation passed (REQ-EMG-009). */
            }
        @EngineeringRelationship about 'TR-ARTIFACTS-REGENERATED' {
            sourceId = "TR-ARTIFACTS-REGENERATED";
            conceptKind = "transition";
            relationshipKind = "machine_transition";
        }
        transition 'TR-ARTIFACTS-VALIDATED'
            first 'STATE-ARTIFACTS-REGENERATING'
            accept 'on-EVT-VALIDATION-PASSED' :> 'EVT-VALIDATION-PASSED'
            do assign validated := true
            then 'STATE-ARTIFACTS-REGENERATING' {
                doc /* The validation and tests of the generation run pass, so artifact generation may proceed (REQ-EMG-009). */
            }
        @EngineeringRelationship about 'TR-ARTIFACTS-VALIDATED' {
            sourceId = "TR-ARTIFACTS-VALIDATED";
            conceptKind = "transition";
            relationshipKind = "machine_transition";
        }
        // invariant INV-ARTIFACTS-FRESH-VALIDATED is not expressible in SysML v2: in_state(...) has no SysML v2 expression: SysML has no state-test operator
        //     authored: in_state(STATE-ARTIFACTS-FRESH) implies validated
        // invariant INV-ARTIFACTS-STALE-NOT-VALIDATED is not expressible in SysML v2: in_state(...) has no SysML v2 expression: SysML has no state-test operator
        //     authored: in_state(STATE-ARTIFACTS-STALE) implies not validated
    }

    @EngineeringElement {
        sourceId = "SM-GO-BUNDLE-SESSION";
        conceptKind = "state_definition";
    }
    state def 'SM-GO-BUNDLE-SESSION' {
        doc /* What a Go consumer of the root package holds while it works with one model - nothing, a loaded bundle, a bundle whose diagnostics hold no error or a bundle whose diagnostics hold an error. A bundle is a snapshot that the engine never refreshes; when a model file changes the consumer loads again, which starts a new session, so the machine ends in valid or rejected. Implemented by FU-MODEL-LOADER. */
        attribute bundleHeld : Boolean := false;
        attribute errorsFound : Boolean := false;
        entry;
        then 'STATE-GO-BUNDLE-ABSENT';
        state 'STATE-GO-BUNDLE-ABSENT';
        @EngineeringElement about 'STATE-GO-BUNDLE-ABSENT' {
            sourceId = "STATE-GO-BUNDLE-ABSENT";
            conceptKind = "state_usage";
        }
        state 'STATE-GO-BUNDLE-LOADED';
        @EngineeringElement about 'STATE-GO-BUNDLE-LOADED' {
            sourceId = "STATE-GO-BUNDLE-LOADED";
            conceptKind = "state_usage";
        }
        state 'STATE-GO-BUNDLE-REJECTED';
        @EngineeringElement about 'STATE-GO-BUNDLE-REJECTED' {
            sourceId = "STATE-GO-BUNDLE-REJECTED";
            conceptKind = "state_usage";
        }
        state 'STATE-GO-BUNDLE-VALID';
        @EngineeringElement about 'STATE-GO-BUNDLE-VALID' {
            sourceId = "STATE-GO-BUNDLE-VALID";
            conceptKind = "state_usage";
        }
        succession 'REL-1EFE19CA04451480' first 'STATE-GO-BUNDLE-REJECTED' then done;
        @EngineeringRelationship about 'REL-1EFE19CA04451480' {
            sourceId = "REL-1EFE19CA04451480";
            conceptKind = "succession";
            relationshipKind = "machine_final";
        }
        succession 'REL-232A93C77C2A83C4' first 'STATE-GO-BUNDLE-VALID' then done;
        @EngineeringRelationship about 'REL-232A93C77C2A83C4' {
            sourceId = "REL-232A93C77C2A83C4";
            conceptKind = "succession";
            relationshipKind = "machine_final";
        }
        transition 'TR-GO-BUNDLE-LOAD-FAILS'
            first 'STATE-GO-BUNDLE-ABSENT'
            accept 'on-EVT-GO-BUNDLE-LOAD-FAILED' :> 'EVT-GO-BUNDLE-LOAD-FAILED'
            then 'STATE-GO-BUNDLE-ABSENT' {
                doc /* A document does not load, so the call returns the error and the empty bundle and the consumer still holds none. */
            }
        @EngineeringRelationship about 'TR-GO-BUNDLE-LOAD-FAILS' {
            sourceId = "TR-GO-BUNDLE-LOAD-FAILS";
            conceptKind = "transition";
            relationshipKind = "machine_transition";
        }
        transition 'TR-GO-BUNDLE-LOADS'
            first 'STATE-GO-BUNDLE-ABSENT'
            accept 'on-EVT-GO-BUNDLE-LOADED' :> 'EVT-GO-BUNDLE-LOADED'
            do assign bundleHeld := true
            then 'STATE-GO-BUNDLE-LOADED' {
                doc /* LoadBundle or LoadBundleAtRef read every document of the model and return the bundle. */
            }
        @EngineeringRelationship about 'TR-GO-BUNDLE-LOADS' {
            sourceId = "TR-GO-BUNDLE-LOADS";
            conceptKind = "transition";
            relationshipKind = "machine_transition";
        }
        transition 'TR-GO-BUNDLE-REJECTED'
            first 'STATE-GO-BUNDLE-LOADED'
            accept 'on-EVT-VALIDATION-FAILED' :> 'EVT-VALIDATION-FAILED'
            do assign errorsFound := true
            then 'STATE-GO-BUNDLE-REJECTED' {
                doc /* ValidateBundle returns diagnostics that hold one or more errors. */
            }
        @EngineeringRelationship about 'TR-GO-BUNDLE-REJECTED' {
            sourceId = "TR-GO-BUNDLE-REJECTED";
            conceptKind = "transition";
            relationshipKind = "machine_transition";
        }
        transition 'TR-GO-BUNDLE-VALIDATES'
            first 'STATE-GO-BUNDLE-LOADED'
            accept 'on-EVT-VALIDATION-PASSED' :> 'EVT-VALIDATION-PASSED'
            do assign errorsFound := false
            then 'STATE-GO-BUNDLE-VALID' {
                doc /* ValidateBundle returns diagnostics that hold no error. */
            }
        @EngineeringRelationship about 'TR-GO-BUNDLE-VALIDATES' {
            sourceId = "TR-GO-BUNDLE-VALIDATES";
            conceptKind = "transition";
            relationshipKind = "machine_transition";
        }
        // invariant INV-GO-ABSENT-HOLDS-NO-BUNDLE is not expressible in SysML v2: in_state(...) has no SysML v2 expression: SysML has no state-test operator
        //     authored: in_state(STATE-GO-BUNDLE-ABSENT) implies not bundleHeld
        // invariant INV-GO-HELD-BUNDLE-WAS-LOADED is not expressible in SysML v2: in_state(...) has no SysML v2 expression: SysML has no state-test operator
        //     authored: bundleHeld or in_state(STATE-GO-BUNDLE-ABSENT)
        // invariant INV-GO-REJECTED-HAS-ERROR is not expressible in SysML v2: in_state(...) has no SysML v2 expression: SysML has no state-test operator
        //     authored: in_state(STATE-GO-BUNDLE-REJECTED) implies errorsFound
        // invariant INV-GO-VALID-HAS-NO-ERROR is not expressible in SysML v2: in_state(...) has no SysML v2 expression: SysML has no state-test operator
        //     authored: in_state(STATE-GO-BUNDLE-VALID) implies not errorsFound
    }

    @EngineeringElement {
        sourceId = "SM-LINK-LIFECYCLE";
        conceptKind = "state_definition";
    }
    state def 'SM-LINK-LIFECYCLE' {
        doc /* One requirement link from the moment it is written until it is accepted, found suspect or found broken. The variable reviewed records that a reviewer and date were recorded for the link. Implemented by FU-ALLOCATION-TRACE. */
        attribute reviewed : Boolean := false;
        entry;
        then 'STATE-LINK-ABSENT';
        state 'STATE-LINK-ABSENT';
        @EngineeringElement about 'STATE-LINK-ABSENT' {
            sourceId = "STATE-LINK-ABSENT";
            conceptKind = "state_usage";
        }
        state 'STATE-LINK-ACCEPTED';
        @EngineeringElement about 'STATE-LINK-ACCEPTED' {
            sourceId = "STATE-LINK-ACCEPTED";
            conceptKind = "state_usage";
        }
        state 'STATE-LINK-BROKEN';
        @EngineeringElement about 'STATE-LINK-BROKEN' {
            sourceId = "STATE-LINK-BROKEN";
            conceptKind = "state_usage";
        }
        state 'STATE-LINK-CLAIMED';
        @EngineeringElement about 'STATE-LINK-CLAIMED' {
            sourceId = "STATE-LINK-CLAIMED";
            conceptKind = "state_usage";
        }
        state 'STATE-LINK-SUSPECT';
        @EngineeringElement about 'STATE-LINK-SUSPECT' {
            sourceId = "STATE-LINK-SUSPECT";
            conceptKind = "state_usage";
        }
        transition 'TR-LINK-ACCEPT'
            first 'STATE-LINK-CLAIMED'
            accept 'on-EVT-LINK-REVIEW-REQUESTED' :> 'EVT-LINK-REVIEW-REQUESTED'
            do assign reviewed := true
            then 'STATE-LINK-ACCEPTED' {
                doc /* On link review requested (engws review-links --accept by a model actor) a claimed link is accepted and its reviewer and date are recorded (REQ-EMG-101). */
            }
        @EngineeringRelationship about 'TR-LINK-ACCEPT' {
            sourceId = "TR-LINK-ACCEPT";
            conceptKind = "transition";
            relationshipKind = "machine_transition";
        }
        transition 'TR-LINK-ADD'
            first 'STATE-LINK-ABSENT'
            accept 'on-EVT-LINK-ADD-REQUESTED' :> 'EVT-LINK-ADD-REQUESTED'
            then 'STATE-LINK-CLAIMED' {
                doc /* engws link add writes a claimed link pinned to the dependency version (REQ-EMG-119). */
            }
        @EngineeringRelationship about 'TR-LINK-ADD' {
            sourceId = "TR-LINK-ADD";
            conceptKind = "transition";
            relationshipKind = "machine_transition";
        }
        transition 'TR-LINK-BREAK'
            first 'STATE-LINK-ACCEPTED'
            accept 'on-EVT-MODEL-UPDATED' :> 'EVT-MODEL-UPDATED'
            then 'STATE-LINK-BROKEN' {
                doc /* On model updated, a child item missing at the published dependency pin breaks an accepted link (REQ-EMG-097, REQ-EMG-094). */
            }
        @EngineeringRelationship about 'TR-LINK-BREAK' {
            sourceId = "TR-LINK-BREAK";
            conceptKind = "transition";
            relationshipKind = "machine_transition";
        }
        transition 'TR-LINK-CONTRACT-DIFF'
            first 'STATE-LINK-ACCEPTED'
            accept 'on-EVT-CONTRACT-DIFF-REQUESTED' :> 'EVT-CONTRACT-DIFF-REQUESTED'
            then 'STATE-LINK-ACCEPTED' {
                doc /* A child's contract diff states the semver impact of the changes its users' links will see and leaves the link as it is (REQ-EMG-102). */
            }
        @EngineeringRelationship about 'TR-LINK-CONTRACT-DIFF' {
            sourceId = "TR-LINK-CONTRACT-DIFF";
            conceptKind = "transition";
            relationshipKind = "machine_transition";
        }
        transition 'TR-LINK-MISMATCH'
            first 'STATE-LINK-ACCEPTED'
            accept 'on-EVT-DEPENDENCY-BUMP-REQUESTED' :> 'EVT-DEPENDENCY-BUMP-REQUESTED'
            then 'STATE-LINK-SUSPECT' {
                doc /* On dependency bump requested, a changed meaning of the child item or a realizer, or a reviewed version that cannot be resolved, leaves an accepted link at its old pin, version-mismatched (REQ-EMG-100, REQ-EMG-094). */
            }
        @EngineeringRelationship about 'TR-LINK-MISMATCH' {
            sourceId = "TR-LINK-MISMATCH";
            conceptKind = "transition";
            relationshipKind = "machine_transition";
        }
        transition 'TR-LINK-REACCEPT'
            first 'STATE-LINK-SUSPECT'
            accept 'on-EVT-LINK-REVIEW-REQUESTED' :> 'EVT-LINK-REVIEW-REQUESTED'
            do assign reviewed := true
            then 'STATE-LINK-ACCEPTED' {
                doc /* On link review requested (engws review-links --accept) a version-mismatched link is pinned to the dependency version and accepted again (REQ-EMG-101). */
            }
        @EngineeringRelationship about 'TR-LINK-REACCEPT' {
            sourceId = "TR-LINK-REACCEPT";
            conceptKind = "transition";
            relationshipKind = "machine_transition";
        }
        transition 'TR-LINK-RELEASE-CHECK'
            first 'STATE-LINK-ACCEPTED'
            accept 'on-EVT-RELEASE-CHECK-REQUESTED' :> 'EVT-RELEASE-CHECK-REQUESTED'
            then 'STATE-LINK-ACCEPTED' {
                doc /* A release is refused while it pins unreleased dependencies or under-states a contract change; the link itself stays accepted (REQ-EMG-103). */
            }
        @EngineeringRelationship about 'TR-LINK-RELEASE-CHECK' {
            sourceId = "TR-LINK-RELEASE-CHECK";
            conceptKind = "transition";
            relationshipKind = "machine_transition";
        }
        transition 'TR-LINK-REMOVE'
            first 'STATE-LINK-BROKEN'
            accept 'on-EVT-MODEL-UPDATED' :> 'EVT-MODEL-UPDATED'
            do assign reviewed := false
            then 'STATE-LINK-ABSENT' {
                doc /* A broken link is removed from the model (or relinked, which records a new claimed link), so no link is recorded any more and its review is gone (REQ-EMG-097). */
            }
        @EngineeringRelationship about 'TR-LINK-REMOVE' {
            sourceId = "TR-LINK-REMOVE";
            conceptKind = "transition";
            relationshipKind = "machine_transition";
        }
        // invariant INV-LINK-ACCEPTED-REVIEWED is not expressible in SysML v2: in_state(...) has no SysML v2 expression: SysML has no state-test operator
        //     authored: in_state(STATE-LINK-ACCEPTED) implies reviewed
        // invariant INV-LINK-UNREVIEWED-NOT-ACCEPTED is not expressible in SysML v2: in_state(...) has no SysML v2 expression: SysML has no state-test operator
        //     authored: (in_state(STATE-LINK-ABSENT) or in_state(STATE-LINK-CLAIMED)) implies not reviewed
    }

    @EngineeringElement {
        sourceId = "SM-MCP-SESSION";
        conceptKind = "state_definition";
    }
    state def 'SM-MCP-SESSION' {
        doc /* Whether the model a running MCP server holds equals the model files on disk. The server compares a content fingerprint of the model files on every tool call and reloads when it changed, so a result always reflects the files at call time. Implemented by FU-MCP-SERVER. */
        attribute fingerprintMatches : Boolean := true;
        attribute reloadFails : Boolean := false;
        attribute lastCallFailed : Boolean := false;
        entry;
        then 'STATE-MCP-MODEL-CURRENT';
        state 'STATE-MCP-MODEL-CURRENT';
        @EngineeringElement about 'STATE-MCP-MODEL-CURRENT' {
            sourceId = "STATE-MCP-MODEL-CURRENT";
            conceptKind = "state_usage";
        }
        state 'STATE-MCP-MODEL-OUTDATED';
        @EngineeringElement about 'STATE-MCP-MODEL-OUTDATED' {
            sourceId = "STATE-MCP-MODEL-OUTDATED";
            conceptKind = "state_usage";
        }
        transition 'TR-MCP-CALL-RELOADS'
            first 'STATE-MCP-MODEL-OUTDATED'
            accept 'on-EVT-MCP-TOOL-CALL-RECEIVED' :> 'EVT-MCP-TOOL-CALL-RECEIVED'
            if not reloadFails
            do action {
                // simultaneous assignment: every right-hand side reads the pre-transition values
                assign fingerprintMatches := true;
                assign lastCallFailed := false;
            }
            then 'STATE-MCP-MODEL-CURRENT' {
                doc /* A tool call finds the fingerprint of the model files changed and the files load, so it reloads the model before it answers and the result is built from the files at call time (REQ-EMG-089). */
            }
        @EngineeringRelationship about 'TR-MCP-CALL-RELOADS' {
            sourceId = "TR-MCP-CALL-RELOADS";
            conceptKind = "transition";
            relationshipKind = "machine_transition";
        }
        transition 'TR-MCP-CALL-SERVED'
            first 'STATE-MCP-MODEL-CURRENT'
            accept 'on-EVT-MCP-TOOL-CALL-RECEIVED' :> 'EVT-MCP-TOOL-CALL-RECEIVED'
            then 'STATE-MCP-MODEL-CURRENT' {
                doc /* A tool call finds the fingerprint unchanged and answers from the held model (REQ-EMG-007, REQ-EMG-089). */
            }
        @EngineeringRelationship about 'TR-MCP-CALL-SERVED' {
            sourceId = "TR-MCP-CALL-SERVED";
            conceptKind = "transition";
            relationshipKind = "machine_transition";
        }
        transition 'TR-MCP-FILES-LOADABILITY-CHANGES'
            first 'STATE-MCP-MODEL-OUTDATED'
            accept 'on-EVT-MODEL-UPDATED' :> 'EVT-MODEL-UPDATED'
            do assign reloadFails := not reloadFails
            then 'STATE-MCP-MODEL-OUTDATED' {
                doc /* A further edit of the model files while the held model is outdated breaks them so they no longer load, or repairs them so they load again; the held model stays outdated either way (REQ-EMG-089). */
            }
        @EngineeringRelationship about 'TR-MCP-FILES-LOADABILITY-CHANGES' {
            sourceId = "TR-MCP-FILES-LOADABILITY-CHANGES";
            conceptKind = "transition";
            relationshipKind = "machine_transition";
        }
        transition 'TR-MCP-MODEL-FILE-CHANGES'
            first 'STATE-MCP-MODEL-CURRENT'
            accept 'on-EVT-MODEL-UPDATED' :> 'EVT-MODEL-UPDATED'
            do assign fingerprintMatches := false
            then 'STATE-MCP-MODEL-OUTDATED' {
                doc /* A model file is edited, by an author or by the server's own model.patch, while the server runs. */
            }
        @EngineeringRelationship about 'TR-MCP-MODEL-FILE-CHANGES' {
            sourceId = "TR-MCP-MODEL-FILE-CHANGES";
            conceptKind = "transition";
            relationshipKind = "machine_transition";
        }
        transition 'TR-MCP-RELOAD-FAILS'
            first 'STATE-MCP-MODEL-OUTDATED'
            accept 'on-EVT-MCP-TOOL-CALL-RECEIVED' :> 'EVT-MCP-TOOL-CALL-RECEIVED'
            if reloadFails
            do assign lastCallFailed := true
            then 'STATE-MCP-MODEL-OUTDATED' {
                doc /* A tool call finds the fingerprint changed but the reload of the model files fails, so it returns the error -32001 instead of a result, keeps the old fingerprint and the loaded model, and the model stays outdated so the next call retries (REQ-EMG-089, REQ-EMG-007). */
            }
        @EngineeringRelationship about 'TR-MCP-RELOAD-FAILS' {
            sourceId = "TR-MCP-RELOAD-FAILS";
            conceptKind = "transition";
            relationshipKind = "machine_transition";
        }
        // invariant INV-MCP-CURRENT-FINGERPRINT-MATCHES is not expressible in SysML v2: in_state(...) has no SysML v2 expression: SysML has no state-test operator
        //     authored: in_state(STATE-MCP-MODEL-CURRENT) implies fingerprintMatches
        // invariant INV-MCP-FAILED-CALL-KEEPS-OUTDATED is not expressible in SysML v2: in_state(...) has no SysML v2 expression: SysML has no state-test operator
        //     authored: lastCallFailed implies (in_state(STATE-MCP-MODEL-OUTDATED) and not fingerprintMatches)
        // invariant INV-MCP-OUTDATED-FINGERPRINT-DIFFERS is not expressible in SysML v2: in_state(...) has no SysML v2 expression: SysML has no state-test operator
        //     authored: in_state(STATE-MCP-MODEL-OUTDATED) implies not fingerprintMatches
        // invariant INV-MCP-UNLOADABLE-FILES-NOT-CURRENT is not expressible in SysML v2: in_state(...) has no SysML v2 expression: SysML has no state-test operator
        //     authored: reloadFails implies in_state(STATE-MCP-MODEL-OUTDATED)
    }

    @EngineeringElement {
        sourceId = "SM-MODEL-VALIDATION";
        conceptKind = "state_definition";
    }
    state def 'SM-MODEL-VALIDATION' {
        doc /* Whether the authored model passes validation, from the validation engine's point of view. A failed validation blocks generation and trusted use until a model update resolves the diagnostics. Implemented by FU-VALIDATION-ENGINE. */
        attribute generationPermitted : Boolean := true;
        entry;
        then 'STATE-MODEL-VALID';
        state 'STATE-MODEL-INVALID';
        @EngineeringElement about 'STATE-MODEL-INVALID' {
            sourceId = "STATE-MODEL-INVALID";
            conceptKind = "state_usage";
        }
        state 'STATE-MODEL-VALID';
        @EngineeringElement about 'STATE-MODEL-VALID' {
            sourceId = "STATE-MODEL-VALID";
            conceptKind = "state_usage";
        }
        transition 'TR-MODEL-CHECK-INVALID'
            first 'STATE-MODEL-INVALID'
            accept 'on-EVT-MODEL-CHECK-REQUESTED' :> 'EVT-MODEL-CHECK-REQUESTED'
            then 'STATE-MODEL-INVALID' {
                doc /* A model check reads an invalid model and reports its diagnostics, among them the errors that block; it writes nothing, so the model stays invalid until a model update resolves them. */
            }
        @EngineeringRelationship about 'TR-MODEL-CHECK-INVALID' {
            sourceId = "TR-MODEL-CHECK-INVALID";
            conceptKind = "transition";
            relationshipKind = "machine_transition";
        }
        transition 'TR-MODEL-CHECK-VALID'
            first 'STATE-MODEL-VALID'
            accept 'on-EVT-MODEL-CHECK-REQUESTED' :> 'EVT-MODEL-CHECK-REQUESTED'
            then 'STATE-MODEL-VALID' {
                doc /* A model check reads a valid model and reports its diagnostics (none that block); it writes nothing, so the model stays valid. */
            }
        @EngineeringRelationship about 'TR-MODEL-CHECK-VALID' {
            sourceId = "TR-MODEL-CHECK-VALID";
            conceptKind = "transition";
            relationshipKind = "machine_transition";
        }
        transition 'TR-MODEL-STATUS-SUGGEST'
            first 'STATE-MODEL-VALID'
            accept 'on-EVT-STATUS-SUGGEST-REQUESTED' :> 'EVT-STATUS-SUGGEST-REQUESTED'
            then 'STATE-MODEL-VALID' {
                doc /* engws status-suggest reads a valid model and its tree's evidence and writes nothing, so the model stays valid (REQ-EMG-122). */
            }
        @EngineeringRelationship about 'TR-MODEL-STATUS-SUGGEST' {
            sourceId = "TR-MODEL-STATUS-SUGGEST";
            conceptKind = "transition";
            relationshipKind = "machine_transition";
        }
        transition 'TR-MODEL-VALIDATION-FAILS'
            first 'STATE-MODEL-VALID'
            accept 'on-EVT-VALIDATION-FAILED' :> 'EVT-VALIDATION-FAILED'
            do assign generationPermitted := false
            then 'STATE-MODEL-INVALID' {
                doc /* Validation or schema checks report errors, so generation and trusted use are blocked. */
            }
        @EngineeringRelationship about 'TR-MODEL-VALIDATION-FAILS' {
            sourceId = "TR-MODEL-VALIDATION-FAILS";
            conceptKind = "transition";
            relationshipKind = "machine_transition";
        }
        transition 'TR-MODEL-VALIDATION-RECOVERS'
            first 'STATE-MODEL-INVALID'
            accept 'on-EVT-MODEL-UPDATED' :> 'EVT-MODEL-UPDATED'
            do assign generationPermitted := true
            then 'STATE-MODEL-VALID' {
                doc /* Model becomes valid after an update resolves the diagnostics. */
            }
        @EngineeringRelationship about 'TR-MODEL-VALIDATION-RECOVERS' {
            sourceId = "TR-MODEL-VALIDATION-RECOVERS";
            conceptKind = "transition";
            relationshipKind = "machine_transition";
        }
        // invariant INV-MODEL-GENERATION-ONLY-WHEN-VALID is not expressible in SysML v2: in_state(...) has no SysML v2 expression: SysML has no state-test operator
        //     authored: generationPermitted implies in_state(STATE-MODEL-VALID)
    }

    @EngineeringElement {
        sourceId = "SM-REQUIREMENTS-DELTA";
        conceptKind = "state_definition";
    }
    state def 'SM-REQUIREMENTS-DELTA' {
        doc /* One requirements delta from the moment it is received until it is rejected or atomically applied. The variable written records that the requirements document was replaced; validate and diff never write it. Implemented by FU-MODEL-CHANGE. */
        attribute written : Boolean := false;
        attribute locked : Boolean := false;
        attribute otherHoldsLock : Boolean := false;
        attribute candidateValid : Boolean := false;
        attribute sourceUnchanged : Boolean := true;
        entry;
        then 'STATE-DELTA-NONE';
        state 'STATE-DELTA-APPLIED';
        @EngineeringElement about 'STATE-DELTA-APPLIED' {
            sourceId = "STATE-DELTA-APPLIED";
            conceptKind = "state_usage";
        }
        state 'STATE-DELTA-LOCKED';
        @EngineeringElement about 'STATE-DELTA-LOCKED' {
            sourceId = "STATE-DELTA-LOCKED";
            conceptKind = "state_usage";
        }
        state 'STATE-DELTA-NONE';
        @EngineeringElement about 'STATE-DELTA-NONE' {
            sourceId = "STATE-DELTA-NONE";
            conceptKind = "state_usage";
        }
        state 'STATE-DELTA-PLANNED';
        @EngineeringElement about 'STATE-DELTA-PLANNED' {
            sourceId = "STATE-DELTA-PLANNED";
            conceptKind = "state_usage";
        }
        state 'STATE-DELTA-PLANNING';
        @EngineeringElement about 'STATE-DELTA-PLANNING' {
            sourceId = "STATE-DELTA-PLANNING";
            conceptKind = "state_usage";
        }
        state 'STATE-DELTA-REFUSED';
        @EngineeringElement about 'STATE-DELTA-REFUSED' {
            sourceId = "STATE-DELTA-REFUSED";
            conceptKind = "state_usage";
        }
        transition 'TR-DELTA-APPLY'
            first 'STATE-DELTA-LOCKED'
            accept 'on-EVT-REQUIREMENTS-DELTA-APPLY-REQUESTED' :> 'EVT-REQUIREMENTS-DELTA-APPLY-REQUESTED'
            if locked and candidateValid and sourceUnchanged
            do action {
                // simultaneous assignment: every right-hand side reads the pre-transition values
                assign written := true;
                assign locked := false;
            }
            then 'STATE-DELTA-APPLIED' {
                doc /* With the lock held, a candidate without blocking diagnostics and a requirements document unchanged since it was planned, the candidate atomically replaces the requirements document and the lock is released (REQ-EMG-033). */
            }
        @EngineeringRelationship about 'TR-DELTA-APPLY' {
            sourceId = "TR-DELTA-APPLY";
            conceptKind = "transition";
            relationshipKind = "machine_transition";
        }
        transition 'TR-DELTA-CANDIDATE-INVALIDATED'
            first 'STATE-DELTA-LOCKED'
            accept 'on-EVT-VALIDATION-FAILED' :> 'EVT-VALIDATION-FAILED'
            if candidateValid
            do assign candidateValid := false
            then 'STATE-DELTA-LOCKED' {
                doc /* The delta planned again under the lock yields a candidate with blocking diagnostics, for example because the model changed since the earlier dry run (REQ-EMG-032, REQ-EMG-033). */
            }
        @EngineeringRelationship about 'TR-DELTA-CANDIDATE-INVALIDATED' {
            sourceId = "TR-DELTA-CANDIDATE-INVALIDATED";
            conceptKind = "transition";
            relationshipKind = "machine_transition";
        }
        transition 'TR-DELTA-LOCK'
            first 'STATE-DELTA-PLANNED'
            accept 'on-EVT-REQUIREMENTS-DELTA-APPLY-REQUESTED' :> 'EVT-REQUIREMENTS-DELTA-APPLY-REQUESTED'
            if not otherHoldsLock
            do assign locked := true
            then 'STATE-DELTA-LOCKED' {
                doc /* Apply is requested and no other run holds the requirements change lock, so this run takes it before it plans the delta again (REQ-EMG-033). */
            }
        @EngineeringRelationship about 'TR-DELTA-LOCK' {
            sourceId = "TR-DELTA-LOCK";
            conceptKind = "transition";
            relationshipKind = "machine_transition";
        }
        transition 'TR-DELTA-LOCK-BUSY'
            first 'STATE-DELTA-PLANNED'
            accept 'on-EVT-REQUIREMENTS-DELTA-APPLY-REQUESTED' :> 'EVT-REQUIREMENTS-DELTA-APPLY-REQUESTED'
            if otherHoldsLock
            then 'STATE-DELTA-REFUSED' {
                doc /* Apply is requested while another run holds the requirements change lock, so it fails with requirements change already in progress and writes nothing (REQ-EMG-033). */
            }
        @EngineeringRelationship about 'TR-DELTA-LOCK-BUSY' {
            sourceId = "TR-DELTA-LOCK-BUSY";
            conceptKind = "transition";
            relationshipKind = "machine_transition";
        }
        transition 'TR-DELTA-OTHER-RUN-LOCKS'
            first 'STATE-DELTA-PLANNED'
            accept 'on-EVT-REQUIREMENTS-LOCK-CHANGED-BY-OTHER-RUN' :> 'EVT-REQUIREMENTS-LOCK-CHANGED-BY-OTHER-RUN'
            if not otherHoldsLock
            do assign otherHoldsLock := true
            then 'STATE-DELTA-PLANNED' {
                doc /* Another engchange run takes the requirements change lock; it can only do so while this run does not hold it (REQ-EMG-033). */
            }
        @EngineeringRelationship about 'TR-DELTA-OTHER-RUN-LOCKS' {
            sourceId = "TR-DELTA-OTHER-RUN-LOCKS";
            conceptKind = "transition";
            relationshipKind = "machine_transition";
        }
        transition 'TR-DELTA-OTHER-RUN-UNLOCKS'
            first 'STATE-DELTA-PLANNED'
            accept 'on-EVT-REQUIREMENTS-LOCK-CHANGED-BY-OTHER-RUN' :> 'EVT-REQUIREMENTS-LOCK-CHANGED-BY-OTHER-RUN'
            if otherHoldsLock
            do assign otherHoldsLock := false
            then 'STATE-DELTA-PLANNED' {
                doc /* Another engchange run releases the requirements change lock (REQ-EMG-033). */
            }
        @EngineeringRelationship about 'TR-DELTA-OTHER-RUN-UNLOCKS' {
            sourceId = "TR-DELTA-OTHER-RUN-UNLOCKS";
            conceptKind = "transition";
            relationshipKind = "machine_transition";
        }
        transition 'TR-DELTA-RECEIVE'
            first 'STATE-DELTA-NONE'
            accept 'on-EVT-REQUIREMENTS-DELTA-RECEIVED' :> 'EVT-REQUIREMENTS-DELTA-RECEIVED'
            do action {
                // simultaneous assignment: every right-hand side reads the pre-transition values
                assign candidateValid := false;
                assign sourceUnchanged := true;
            }
            then 'STATE-DELTA-PLANNING' {
                doc /* A delta is received and the strict decode and the stable-ID operation uniqueness check begin (REQ-EMG-031). */
            }
        @EngineeringRelationship about 'TR-DELTA-RECEIVE' {
            sourceId = "TR-DELTA-RECEIVE";
            conceptKind = "transition";
            relationshipKind = "machine_transition";
        }
        transition 'TR-DELTA-RECEIVE-AFTER-APPLY'
            first 'STATE-DELTA-APPLIED'
            accept 'on-EVT-REQUIREMENTS-DELTA-RECEIVED' :> 'EVT-REQUIREMENTS-DELTA-RECEIVED'
            do action {
                // simultaneous assignment: every right-hand side reads the pre-transition values
                assign written := false;
                assign candidateValid := false;
                assign sourceUnchanged := true;
            }
            then 'STATE-DELTA-PLANNING' {
                doc /* A new delta follows an applied one before the model update was seen (REQ-EMG-031). */
            }
        @EngineeringRelationship about 'TR-DELTA-RECEIVE-AFTER-APPLY' {
            sourceId = "TR-DELTA-RECEIVE-AFTER-APPLY";
            conceptKind = "transition";
            relationshipKind = "machine_transition";
        }
        transition 'TR-DELTA-RECEIVE-AFTER-REFUSAL'
            first 'STATE-DELTA-REFUSED'
            accept 'on-EVT-REQUIREMENTS-DELTA-RECEIVED' :> 'EVT-REQUIREMENTS-DELTA-RECEIVED'
            do action {
                // simultaneous assignment: every right-hand side reads the pre-transition values
                assign candidateValid := false;
                assign sourceUnchanged := true;
            }
            then 'STATE-DELTA-PLANNING' {
                doc /* A new delta follows a refused apply and is decoded strictly again (REQ-EMG-031). */
            }
        @EngineeringRelationship about 'TR-DELTA-RECEIVE-AFTER-REFUSAL' {
            sourceId = "TR-DELTA-RECEIVE-AFTER-REFUSAL";
            conceptKind = "transition";
            relationshipKind = "machine_transition";
        }
        transition 'TR-DELTA-REFUSE-CHANGED'
            first 'STATE-DELTA-LOCKED'
            accept 'on-EVT-REQUIREMENTS-DELTA-APPLY-REQUESTED' :> 'EVT-REQUIREMENTS-DELTA-APPLY-REQUESTED'
            if candidateValid and not sourceUnchanged
            do assign locked := false
            then 'STATE-DELTA-REFUSED' {
                doc /* The requirements document changed while the delta was being planned, so apply fails with requirements changed while delta was being planned, releases the lock and writes nothing (REQ-EMG-033). */
            }
        @EngineeringRelationship about 'TR-DELTA-REFUSE-CHANGED' {
            sourceId = "TR-DELTA-REFUSE-CHANGED";
            conceptKind = "transition";
            relationshipKind = "machine_transition";
        }
        transition 'TR-DELTA-REFUSE-INVALID'
            first 'STATE-DELTA-LOCKED'
            accept 'on-EVT-REQUIREMENTS-DELTA-APPLY-REQUESTED' :> 'EVT-REQUIREMENTS-DELTA-APPLY-REQUESTED'
            if not candidateValid
            do assign locked := false
            then 'STATE-DELTA-REFUSED' {
                doc /* The candidate has blocking diagnostics, so apply fails with requirements delta candidate is invalid, releases the lock and writes nothing (REQ-EMG-033). */
            }
        @EngineeringRelationship about 'TR-DELTA-REFUSE-INVALID' {
            sourceId = "TR-DELTA-REFUSE-INVALID";
            conceptKind = "transition";
            relationshipKind = "machine_transition";
        }
        transition 'TR-DELTA-REJECT'
            first 'STATE-DELTA-PLANNING'
            accept 'on-EVT-VALIDATION-FAILED' :> 'EVT-VALIDATION-FAILED'
            then 'STATE-DELTA-NONE' {
                doc /* The strict decode or the candidate validation fails, so the diagnostics are returned and the requirements document is not modified (REQ-EMG-032). */
            }
        @EngineeringRelationship about 'TR-DELTA-REJECT' {
            sourceId = "TR-DELTA-REJECT";
            conceptKind = "transition";
            relationshipKind = "machine_transition";
        }
        transition 'TR-DELTA-SETTLE'
            first 'STATE-DELTA-APPLIED'
            accept 'on-EVT-MODEL-UPDATED' :> 'EVT-MODEL-UPDATED'
            do assign written := false
            then 'STATE-DELTA-NONE' {
                doc /* The replaced requirements document is seen as a model update, which ends the delta. */
            }
        @EngineeringRelationship about 'TR-DELTA-SETTLE' {
            sourceId = "TR-DELTA-SETTLE";
            conceptKind = "transition";
            relationshipKind = "machine_transition";
        }
        transition 'TR-DELTA-SOURCE-CHANGES'
            first 'STATE-DELTA-LOCKED'
            accept 'on-EVT-MODEL-UPDATED' :> 'EVT-MODEL-UPDATED'
            if sourceUnchanged
            do assign sourceUnchanged := false
            then 'STATE-DELTA-LOCKED' {
                doc /* The requirements document is edited by someone who does not use the lock after the plan read it; the re-read before the write finds it (REQ-EMG-033). */
            }
        @EngineeringRelationship about 'TR-DELTA-SOURCE-CHANGES' {
            sourceId = "TR-DELTA-SOURCE-CHANGES";
            conceptKind = "transition";
            relationshipKind = "machine_transition";
        }
        transition 'TR-DELTA-SUPERSEDE'
            first 'STATE-DELTA-PLANNED'
            accept 'on-EVT-REQUIREMENTS-DELTA-RECEIVED' :> 'EVT-REQUIREMENTS-DELTA-RECEIVED'
            do action {
                // simultaneous assignment: every right-hand side reads the pre-transition values
                assign candidateValid := false;
                assign sourceUnchanged := true;
            }
            then 'STATE-DELTA-PLANNING' {
                doc /* A new delta replaces a planned one that was never applied (REQ-EMG-031). */
            }
        @EngineeringRelationship about 'TR-DELTA-SUPERSEDE' {
            sourceId = "TR-DELTA-SUPERSEDE";
            conceptKind = "transition";
            relationshipKind = "machine_transition";
        }
        transition 'TR-DELTA-VALIDATED'
            first 'STATE-DELTA-PLANNING'
            accept 'on-EVT-REQUIREMENTS-CANDIDATE-VALIDATED' :> 'EVT-REQUIREMENTS-CANDIDATE-VALIDATED'
            do assign candidateValid := true
            then 'STATE-DELTA-PLANNED' {
                doc /* The candidate passes the complete-model validation and the deterministic change summary is produced without writing (REQ-EMG-032, REQ-EMG-034). */
            }
        @EngineeringRelationship about 'TR-DELTA-VALIDATED' {
            sourceId = "TR-DELTA-VALIDATED";
            conceptKind = "transition";
            relationshipKind = "machine_transition";
        }
        // invariant INV-DELTA-APPLIED-WRITTEN is not expressible in SysML v2: in_state(...) has no SysML v2 expression: SysML has no state-test operator
        //     authored: in_state(STATE-DELTA-APPLIED) implies written
        // invariant INV-DELTA-DRY-RUN-NOT-WRITTEN is not expressible in SysML v2: in_state(...) has no SysML v2 expression: SysML has no state-test operator
        //     authored: (in_state(STATE-DELTA-PLANNING) or in_state(STATE-DELTA-PLANNED)) implies not written
        constraint 'INV-DELTA-LOCK-EXCLUSIVE' {
            doc /* Two runs never hold the requirements change lock at the same time. Protects REQ-EMG-033, REQ-EMG-185. */
            locked implies not otherHoldsLock
        }
        @EngineeringElement about 'INV-DELTA-LOCK-EXCLUSIVE' {
            sourceId = "INV-DELTA-LOCK-EXCLUSIVE";
            conceptKind = "constraint_usage";
        }
        // invariant INV-DELTA-LOCK-RELEASED is not expressible in SysML v2: in_state(...) has no SysML v2 expression: SysML has no state-test operator
        //     authored: locked implies in_state(STATE-DELTA-LOCKED)
        // invariant INV-DELTA-REFUSED-NOT-WRITTEN is not expressible in SysML v2: in_state(...) has no SysML v2 expression: SysML has no state-test operator
        //     authored: (in_state(STATE-DELTA-LOCKED) or in_state(STATE-DELTA-REFUSED)) implies not written
        constraint 'INV-DELTA-WRITTEN-CANDIDATE-VALID' {
            doc /* The requirements document is replaced only by a candidate without blocking diagnostics, also when the delta was planned again under the lock. Protects REQ-EMG-032, REQ-EMG-033, REQ-EMG-185. */
            written implies candidateValid
        }
        @EngineeringElement about 'INV-DELTA-WRITTEN-CANDIDATE-VALID' {
            sourceId = "INV-DELTA-WRITTEN-CANDIDATE-VALID";
            conceptKind = "constraint_usage";
        }
        // invariant INV-DELTA-WRITTEN-ONLY-WHEN-APPLIED is not expressible in SysML v2: in_state(...) has no SysML v2 expression: SysML has no state-test operator
        //     authored: written implies in_state(STATE-DELTA-APPLIED)
        constraint 'INV-DELTA-WRITTEN-SOURCE-UNCHANGED' {
            doc /* The requirements document is replaced only when it still equals what the delta was planned from, so no concurrent edit is lost. Protects REQ-EMG-033, REQ-EMG-185. */
            written implies sourceUnchanged
        }
        @EngineeringElement about 'INV-DELTA-WRITTEN-SOURCE-UNCHANGED' {
            sourceId = "INV-DELTA-WRITTEN-SOURCE-UNCHANGED";
            conceptKind = "constraint_usage";
        }
    }

    @EngineeringElement {
        sourceId = "SYS-ENGINEERING-MODEL-GO";
        conceptKind = "engineering_extension";
    }
    attribute 'SYS-ENGINEERING-MODEL-GO';

    @EngineeringElement {
        sourceId = "TB-CHILD-USING-SYSTEM";
        conceptKind = "engineering_extension";
    }
    attribute 'TB-CHILD-USING-SYSTEM';

    @EngineeringElement {
        sourceId = "TB-EXTERNAL-VALIDATION-TOOLS";
        conceptKind = "engineering_extension";
    }
    attribute 'TB-EXTERNAL-VALIDATION-TOOLS';

    @EngineeringElement {
        sourceId = "TB-REPO-WORKSPACE";
        conceptKind = "engineering_extension";
    }
    attribute 'TB-REPO-WORKSPACE';

    @EngineeringElement {
        sourceId = "TM-ACCEPTANCE-RECORD-CHECK";
        conceptKind = "engineering_extension";
    }
    attribute 'TM-ACCEPTANCE-RECORD-CHECK';

    @EngineeringElement {
        sourceId = "TM-ARTIFACT-SCAN-BOUNDS";
        conceptKind = "engineering_extension";
    }
    attribute 'TM-ARTIFACT-SCAN-BOUNDS';

    @EngineeringElement {
        sourceId = "TM-CHILD-USER-NONDISCLOSURE";
        conceptKind = "engineering_extension";
    }
    attribute 'TM-CHILD-USER-NONDISCLOSURE';

    @EngineeringElement {
        sourceId = "TM-FINGERPRINT-COVERAGE";
        conceptKind = "engineering_extension";
    }
    attribute 'TM-FINGERPRINT-COVERAGE';

    @EngineeringElement {
        sourceId = "TM-GIT-REF-VALIDATION";
        conceptKind = "engineering_extension";
    }
    attribute 'TM-GIT-REF-VALIDATION';

    @EngineeringElement {
        sourceId = "TM-GO-WORK-INPUT-VALIDATION";
        conceptKind = "engineering_extension";
    }
    attribute 'TM-GO-WORK-INPUT-VALIDATION';

    @EngineeringElement {
        sourceId = "TM-LINK-REVIEW-RECORD";
        conceptKind = "engineering_extension";
    }
    attribute 'TM-LINK-REVIEW-RECORD';

    @EngineeringElement {
        sourceId = "TM-MCP-PATH-BOUNDARY";
        conceptKind = "engineering_extension";
    }
    attribute 'TM-MCP-PATH-BOUNDARY';

    @EngineeringElement {
        sourceId = "TM-NO-PUBLIC-REGISTRY-DEFAULT";
        conceptKind = "engineering_extension";
    }
    attribute 'TM-NO-PUBLIC-REGISTRY-DEFAULT';

    @EngineeringElement {
        sourceId = "TM-REPO-LOCAL-WRITES";
        conceptKind = "engineering_extension";
    }
    attribute 'TM-REPO-LOCAL-WRITES';

    @EngineeringElement {
        sourceId = "TM-TRACE-COVERAGE";
        conceptKind = "engineering_extension";
    }
    attribute 'TM-TRACE-COVERAGE';

    @EngineeringElement {
        sourceId = "TS-ARTIFACT-PARSE-ABUSE";
        conceptKind = "engineering_extension";
    }
    attribute 'TS-ARTIFACT-PARSE-ABUSE';

    @EngineeringElement {
        sourceId = "TS-CHILD-USER-DISCLOSURE";
        conceptKind = "engineering_extension";
    }
    attribute 'TS-CHILD-USER-DISCLOSURE';

    @EngineeringElement {
        sourceId = "TS-FALSE-LINK-ACCEPTANCE";
        conceptKind = "engineering_extension";
    }
    attribute 'TS-FALSE-LINK-ACCEPTANCE';

    @EngineeringElement {
        sourceId = "TS-FALSE-RISK-ACCEPTANCE";
        conceptKind = "engineering_extension";
    }
    attribute 'TS-FALSE-RISK-ACCEPTANCE';

    @EngineeringElement {
        sourceId = "TS-GIT-REF-OPTION-INJECTION";
        conceptKind = "engineering_extension";
    }
    attribute 'TS-GIT-REF-OPTION-INJECTION';

    @EngineeringElement {
        sourceId = "TS-GO-WORK-INJECTION";
        conceptKind = "engineering_extension";
    }
    attribute 'TS-GO-WORK-INJECTION';

    @EngineeringElement {
        sourceId = "TS-HIDDEN-CHILD-CHANGE";
        conceptKind = "engineering_extension";
    }
    attribute 'TS-HIDDEN-CHILD-CHANGE';

    @EngineeringElement {
        sourceId = "TS-LINK-WRITE-OUTSIDE-REPO";
        conceptKind = "engineering_extension";
    }
    attribute 'TS-LINK-WRITE-OUTSIDE-REPO';

    @EngineeringElement {
        sourceId = "TS-MCP-PATH-TRAVERSAL";
        conceptKind = "engineering_extension";
    }
    attribute 'TS-MCP-PATH-TRAVERSAL';

    @EngineeringElement {
        sourceId = "TS-REGISTRY-MODULE-DISCLOSURE";
        conceptKind = "engineering_extension";
    }
    attribute 'TS-REGISTRY-MODULE-DISCLOSURE';

    @EngineeringElement {
        sourceId = "TS-TRACEABILITY-DRIFT";
        conceptKind = "engineering_extension";
    }
    attribute 'TS-TRACEABILITY-DRIFT';

    @EngineeringElement {
        sourceId = "VER-ACCEPTANCE-RECORD-CHECK";
        conceptKind = "verification_case_usage";
    }
    verification 'VER-ACCEPTANCE-RECORD-CHECK' : EngineeringVerification;

    @EngineeringElement {
        sourceId = "VER-ARTIFACT-FRESHNESS-GATE";
        conceptKind = "verification_case_usage";
    }
    verification 'VER-ARTIFACT-FRESHNESS-GATE' : EngineeringVerification;

    @EngineeringElement {
        sourceId = "VER-ARTIFACT-SCAN-BOUNDS";
        conceptKind = "verification_case_usage";
    }
    verification 'VER-ARTIFACT-SCAN-BOUNDS' : EngineeringVerification;

    @EngineeringElement {
        sourceId = "VER-CHILD-USER-NONDISCLOSURE";
        conceptKind = "verification_case_usage";
    }
    verification 'VER-CHILD-USER-NONDISCLOSURE' : EngineeringVerification;

    @EngineeringElement {
        sourceId = "VER-FINGERPRINT-COVERAGE";
        conceptKind = "verification_case_usage";
    }
    verification 'VER-FINGERPRINT-COVERAGE' : EngineeringVerification;

    @EngineeringElement {
        sourceId = "VER-GIT-REF-VALIDATION";
        conceptKind = "verification_case_usage";
    }
    verification 'VER-GIT-REF-VALIDATION' : EngineeringVerification;

    @EngineeringElement {
        sourceId = "VER-GO-WORK-INPUT-VALIDATION";
        conceptKind = "verification_case_usage";
    }
    verification 'VER-GO-WORK-INPUT-VALIDATION' : EngineeringVerification;

    @EngineeringElement {
        sourceId = "VER-LINK-REVIEW-RECORD";
        conceptKind = "verification_case_usage";
    }
    verification 'VER-LINK-REVIEW-RECORD' : EngineeringVerification;

    @EngineeringElement {
        sourceId = "VER-MCP-PATH-BOUNDARY";
        conceptKind = "verification_case_usage";
    }
    verification 'VER-MCP-PATH-BOUNDARY' : EngineeringVerification;

    @EngineeringElement {
        sourceId = "VER-NO-PUBLIC-REGISTRY-DEFAULT";
        conceptKind = "verification_case_usage";
    }
    verification 'VER-NO-PUBLIC-REGISTRY-DEFAULT' : EngineeringVerification;

    @EngineeringElement {
        sourceId = "VER-REPO-LOCAL-WRITES";
        conceptKind = "verification_case_usage";
    }
    verification 'VER-REPO-LOCAL-WRITES' : EngineeringVerification;

    @EngineeringElement {
        sourceId = "VER-STRICT-MCP-INPUT-SCHEMA";
        conceptKind = "verification_case_usage";
    }
    verification 'VER-STRICT-MCP-INPUT-SCHEMA' : EngineeringVerification;

    @EngineeringElement {
        sourceId = "VER-TRACE-LINK-INTEGRITY";
        conceptKind = "verification_case_usage";
    }
    verification 'VER-TRACE-LINK-INTEGRITY' : EngineeringVerification;

    @EngineeringElement {
        sourceId = "VER-TRACEABILITY-COVERAGE";
        conceptKind = "verification_case_usage";
    }
    verification 'VER-TRACEABILITY-COVERAGE' : EngineeringVerification;

    @EngineeringElement {
        sourceId = "VIEW-ARCHITECTURE-INTENT";
        conceptKind = "view_usage";
    }
    view 'VIEW-ARCHITECTURE-INTENT' : EngineeringView;

    @EngineeringElement {
        sourceId = "VIEW-INTERACTION-FLOW";
        conceptKind = "view_usage";
    }
    view 'VIEW-INTERACTION-FLOW' : EngineeringView;

    @EngineeringElement {
        sourceId = "VIEW-SECURITY";
        conceptKind = "view_usage";
    }
    view 'VIEW-SECURITY' : EngineeringView;

    @EngineeringElement {
        sourceId = "VIEW-STATE-LIFECYCLE";
        conceptKind = "view_usage";
    }
    view 'VIEW-STATE-LIFECYCLE' : EngineeringView;

    @EngineeringElement {
        sourceId = "VIEW-TRACEABILITY";
        conceptKind = "view_usage";
    }
    view 'VIEW-TRACEABILITY' : EngineeringView;

    @EngineeringElement {
        sourceId = "answer-tool-call";
        conceptKind = "action_usage";
    }
    action 'answer-tool-call' : EngineeringAction {
        in item 'input_DO_ARCHITECTURE_MODEL' : 'DO-ARCHITECTURE-MODEL';
        out item 'output_DO_MCP_TOOL_RESULT' : 'DO-MCP-TOOL-RESULT';
        out item 'output_DO_MODEL_AUTHORING_CONTRACT' : 'DO-MODEL-AUTHORING-CONTRACT';
    }

    @EngineeringElement {
        sourceId = "build-entity-index";
        conceptKind = "action_usage";
    }
    action 'build-entity-index' : EngineeringAction {
        inout item 'item_DO_MODEL_BUNDLE' : 'DO-MODEL-BUNDLE';
        inout item 'item_DO_ENTITY_INDEX' : 'DO-ENTITY-INDEX';
    }

    @EngineeringElement {
        sourceId = "build-revision-index";
        conceptKind = "action_usage";
    }
    action 'build-revision-index' : EngineeringAction {
        inout item 'item_DO_MODEL_BUNDLE' : 'DO-MODEL-BUNDLE';
        inout item 'item_DO_ENTITY_INDEX' : 'DO-ENTITY-INDEX';
    }

    @EngineeringElement {
        sourceId = "build-trace-matrix";
        conceptKind = "action_usage";
    }
    action 'build-trace-matrix' : EngineeringAction {
        inout item 'item_DO_TRACE_MATRIX' : 'DO-TRACE-MATRIX';
        inout item 'item_DO_MODEL_DIAGNOSTICS' : 'DO-MODEL-DIAGNOSTICS';
    }

    @EngineeringElement {
        sourceId = "change-requirements";
        conceptKind = "action_usage";
    }
    action 'change-requirements' : EngineeringAction {
        inout item 'item_DO_REQUIREMENTS_DELTA' : 'DO-REQUIREMENTS-DELTA';
        inout item 'item_DO_REQUIREMENTS_DOCUMENT' : 'DO-REQUIREMENTS-DOCUMENT';
    }

    @EngineeringElement {
        sourceId = "check-acceptance";
        conceptKind = "action_usage";
    }
    action 'check-acceptance' : EngineeringAction;

    @EngineeringElement {
        sourceId = "check-arguments";
        conceptKind = "action_usage";
    }
    action 'check-arguments' : EngineeringAction;

    @EngineeringElement {
        sourceId = "check-changed-files";
        conceptKind = "action_usage";
    }
    action 'check-changed-files' : EngineeringAction {
        out item 'output_DO_HEALTH_REPORT' : 'DO-HEALTH-REPORT';
    }

    @EngineeringElement {
        sourceId = "check-model";
        conceptKind = "action_usage";
    }
    action 'check-model' : EngineeringAction {
        in item 'input_DO_CANONICAL_SEMANTIC_MODEL' : 'DO-CANONICAL-SEMANTIC-MODEL';
        out item 'output_DO_MODEL_DIAGNOSTICS' : 'DO-MODEL-DIAGNOSTICS';
    }

    @EngineeringElement {
        sourceId = "diff-models";
        conceptKind = "action_usage";
    }
    action 'diff-models' : EngineeringAction {
        inout item 'item_DO_ENTITY_INDEX' : 'DO-ENTITY-INDEX';
        inout item 'item_DO_MODEL_DIFF' : 'DO-MODEL-DIFF';
    }

    @EngineeringElement {
        sourceId = "edit-model";
        conceptKind = "action_usage";
    }
    action 'edit-model' : EngineeringAction {
        out item 'output_architecture_update' : EngineeringItem;
    }

    @EngineeringElement {
        sourceId = "evaluate-bumped-links";
        conceptKind = "action_usage";
    }
    action 'evaluate-bumped-links' : EngineeringAction;

    @EngineeringElement {
        sourceId = "evaluate-links";
        conceptKind = "action_usage";
    }
    action 'evaluate-links' : EngineeringAction {
        inout item 'item_DO_COMPOSITION_RESULT' : 'DO-COMPOSITION-RESULT';
        inout item 'item_DO_REQUIREMENT_LINK_STATUS' : 'DO-REQUIREMENT-LINK-STATUS';
    }

    @EngineeringElement {
        sourceId = "export-airborne";
        conceptKind = "action_usage";
    }
    action 'export-airborne' : EngineeringAction {
        inout item 'item_DO_ARCHITECTURE_MODEL' : 'DO-ARCHITECTURE-MODEL';
        inout item 'item_DO_AIRBORNE_READINESS_PACKAGE' : 'DO-AIRBORNE-READINESS-PACKAGE';
    }

    @EngineeringElement {
        sourceId = "export-gemara";
        conceptKind = "action_usage";
    }
    action 'export-gemara' : EngineeringAction {
        inout item 'item_DO_ARCHITECTURE_MODEL' : 'DO-ARCHITECTURE-MODEL';
        inout item 'item_DO_GEMARA_DOCUMENTS' : 'DO-GEMARA-DOCUMENTS';
    }

    @EngineeringElement {
        sourceId = "export-lobster";
        conceptKind = "action_usage";
    }
    action 'export-lobster' : EngineeringAction {
        inout item 'item_DO_ARCHITECTURE_MODEL' : 'DO-ARCHITECTURE-MODEL';
        inout item 'item_DO_LOBSTER_ACTIVITY' : 'DO-LOBSTER-ACTIVITY';
    }

    @EngineeringElement {
        sourceId = "export-naf";
        conceptKind = "action_usage";
    }
    action 'export-naf' : EngineeringAction {
        inout item 'item_DO_ARCHITECTURE_MODEL' : 'DO-ARCHITECTURE-MODEL';
        inout item 'item_DO_NAF_V4_ARCHITECTURE' : 'DO-NAF-V4-ARCHITECTURE';
    }

    @EngineeringElement {
        sourceId = "export-oscal";
        conceptKind = "action_usage";
    }
    action 'export-oscal' : EngineeringAction {
        inout item 'item_DO_ARCHITECTURE_MODEL' : 'DO-ARCHITECTURE-MODEL';
        inout item 'item_DO_OSCAL_DOCUMENTS' : 'DO-OSCAL-DOCUMENTS';
    }

    @EngineeringElement {
        sourceId = "export-process";
        conceptKind = "action_usage";
    }
    action 'export-process' : EngineeringAction {
        inout item 'item_DO_ARCHITECTURE_MODEL' : 'DO-ARCHITECTURE-MODEL';
        inout item 'item_DO_PROCESS_PROJECTION' : 'DO-PROCESS-PROJECTION';
    }

    @EngineeringElement {
        sourceId = "export-structurizr";
        conceptKind = "action_usage";
    }
    action 'export-structurizr' : EngineeringAction {
        inout item 'item_DO_ARCHITECTURE_MODEL' : 'DO-ARCHITECTURE-MODEL';
        inout item 'item_DO_STRUCTURIZR_DSL' : 'DO-STRUCTURIZR-DSL';
    }

    @EngineeringElement {
        sourceId = "export-sysml";
        conceptKind = "action_usage";
    }
    action 'export-sysml' : EngineeringAction {
        inout item 'item_DO_ARCHITECTURE_MODEL' : 'DO-ARCHITECTURE-MODEL';
        inout item 'item_DO_SYSML_V2_MODEL' : 'DO-SYSML-V2-MODEL';
    }

    @EngineeringElement {
        sourceId = "export-threat-model";
        conceptKind = "action_usage";
    }
    action 'export-threat-model' : EngineeringAction {
        inout item 'item_DO_ARCHITECTURE_MODEL' : 'DO-ARCHITECTURE-MODEL';
        inout item 'item_DO_THREAT_DRAGON_JSON' : 'DO-THREAT-DRAGON-JSON';
        inout item 'item_DO_OPEN_OTM_JSON' : 'DO-OPEN-OTM-JSON';
    }

    @EngineeringElement {
        sourceId = "export-trlc";
        conceptKind = "action_usage";
    }
    action 'export-trlc' : EngineeringAction {
        inout item 'item_DO_ARCHITECTURE_MODEL' : 'DO-ARCHITECTURE-MODEL';
        inout item 'item_DO_TRLC_REQUIREMENTS' : 'DO-TRLC-REQUIREMENTS';
    }

    @EngineeringElement {
        sourceId = "fail-validation";
        conceptKind = "action_usage";
    }
    action 'fail-validation' : EngineeringAction;

    @EngineeringElement {
        sourceId = "fetch-model-module";
        conceptKind = "action_usage";
    }
    action 'fetch-model-module' : EngineeringAction {
        inout item 'item_DO_MODEL_MODULE_ARCHIVE' : 'DO-MODEL-MODULE-ARCHIVE';
    }

    @EngineeringElement {
        sourceId = "find-code-definitions";
        conceptKind = "action_usage";
    }
    action 'find-code-definitions' : EngineeringAction {
        inout item 'item_DO_CODE_DECLARATIONS' : 'DO-CODE-DECLARATIONS';
    }

    @EngineeringElement {
        sourceId = "follow-naf-specification";
        conceptKind = "action_usage";
    }
    action 'follow-naf-specification' : EngineeringAction {
        inout item 'item_DO_NAF_V4_ARCHITECTURE' : 'DO-NAF-V4-ARCHITECTURE';
    }

    @EngineeringElement {
        sourceId = "generate-artifacts";
        conceptKind = "action_usage";
    }
    action 'generate-artifacts' : EngineeringAction {
        out item 'output_generated_artifacts' : EngineeringItem;
    }

    @EngineeringElement {
        sourceId = "generate-quint";
        conceptKind = "action_usage";
    }
    action 'generate-quint' : EngineeringAction {
        inout item 'item_DO_ARCHITECTURE_MODEL' : 'DO-ARCHITECTURE-MODEL';
        inout item 'item_DO_QUINT_SPECIFICATION' : 'DO-QUINT-SPECIFICATION';
    }

    @EngineeringElement {
        sourceId = "list-code-declarations";
        conceptKind = "action_usage";
    }
    action 'list-code-declarations' : EngineeringAction {
        inout item 'item_DO_MODEL_BUNDLE' : 'DO-MODEL-BUNDLE';
        inout item 'item_DO_CODE_DECLARATIONS' : 'DO-CODE-DECLARATIONS';
    }

    @EngineeringElement {
        sourceId = "load-bundle";
        conceptKind = "action_usage";
    }
    action 'load-bundle' : EngineeringAction {
        inout item 'item_DO_MODEL_BUNDLE' : 'DO-MODEL-BUNDLE';
    }

    @EngineeringElement {
        sourceId = "load-model-documents";
        conceptKind = "action_usage";
    }
    action 'load-model-documents' : EngineeringAction {
        in item 'input_DO_ARCHITECTURE_MODEL' : 'DO-ARCHITECTURE-MODEL';
        out item 'output_DO_CANONICAL_SEMANTIC_MODEL' : 'DO-CANONICAL-SEMANTIC-MODEL';
    }

    @EngineeringElement {
        sourceId = "load-requirements-delta";
        conceptKind = "action_usage";
    }
    action 'load-requirements-delta' : EngineeringAction {
        in item 'input_DO_REQUIREMENTS_DELTA' : 'DO-REQUIREMENTS-DELTA';
    }

    @EngineeringElement {
        sourceId = "load-revision-bundle";
        conceptKind = "action_usage";
    }
    action 'load-revision-bundle' : EngineeringAction {
        inout item 'item_DO_MODEL_BUNDLE' : 'DO-MODEL-BUNDLE';
    }

    @EngineeringElement {
        sourceId = "merge-requirements-candidate";
        conceptKind = "action_usage";
    }
    action 'merge-requirements-candidate' : EngineeringAction {
        in item 'input_DO_REQUIREMENTS_DELTA' : 'DO-REQUIREMENTS-DELTA';
        in item 'input_DO_REQUIREMENTS_DOCUMENT' : 'DO-REQUIREMENTS-DOCUMENT';
        out item 'output_DO_REQUIREMENTS_DIFF' : 'DO-REQUIREMENTS-DIFF';
    }

    @EngineeringElement {
        sourceId = "pin-version";
        conceptKind = "action_usage";
    }
    action 'pin-version' : EngineeringAction;

    @EngineeringElement {
        sourceId = "project-composition";
        conceptKind = "action_usage";
    }
    action 'project-composition' : EngineeringAction {
        inout item 'item_DO_COMPOSITION_RESULT' : 'DO-COMPOSITION-RESULT';
        inout item 'item_DO_MODEL_BUNDLE' : 'DO-MODEL-BUNDLE';
    }

    @EngineeringElement {
        sourceId = "project-process";
        conceptKind = "action_usage";
    }
    action 'project-process' : EngineeringAction {
        inout item 'item_DO_COMPOSITION_RESULT' : 'DO-COMPOSITION-RESULT';
        inout item 'item_DO_PROCESS_PROJECTION' : 'DO-PROCESS-PROJECTION';
    }

    @EngineeringElement {
        sourceId = "publish-artifacts";
        conceptKind = "action_usage";
    }
    action 'publish-artifacts' : EngineeringAction;

    @EngineeringElement {
        sourceId = "read-catalog-usage";
        conceptKind = "action_usage";
    }
    action 'read-catalog-usage' : EngineeringAction {
        inout item 'item_DO_MODEL_BUNDLE' : 'DO-MODEL-BUNDLE';
        inout item 'item_DO_CATALOG_USAGE' : 'DO-CATALOG-USAGE';
    }

    @EngineeringElement {
        sourceId = "read-contract-items";
        conceptKind = "action_usage";
    }
    action 'read-contract-items' : EngineeringAction {
        inout item 'item_DO_MODEL_BUNDLE' : 'DO-MODEL-BUNDLE';
        inout item 'item_DO_CONTRACT_ITEMS' : 'DO-CONTRACT-ITEMS';
    }

    @EngineeringElement {
        sourceId = "read-electronics-sources";
        conceptKind = "action_usage";
    }
    action 'read-electronics-sources' : EngineeringAction {
        in item 'input_DO_ARCHITECTURE_MODEL' : 'DO-ARCHITECTURE-MODEL';
        out item 'output_DO_KICAD_DESIGN' : 'DO-KICAD-DESIGN';
    }

    @EngineeringElement {
        sourceId = "read-kicad-design";
        conceptKind = "action_usage";
    }
    action 'read-kicad-design' : EngineeringAction {
        in item 'input_DO_ARCHITECTURE_MODEL' : 'DO-ARCHITECTURE-MODEL';
        out item 'output_DO_KICAD_DESIGN' : 'DO-KICAD-DESIGN';
    }

    @EngineeringElement {
        sourceId = "read-link-users";
        conceptKind = "action_usage";
    }
    action 'read-link-users' : EngineeringAction {
        inout item 'item_DO_MODEL_BUNDLE' : 'DO-MODEL-BUNDLE';
        inout item 'item_DO_LINK_USE' : 'DO-LINK-USE';
    }

    @EngineeringElement {
        sourceId = "read-lobster-activity";
        conceptKind = "action_usage";
    }
    action 'read-lobster-activity' : EngineeringAction {
        inout item 'item_DO_LOBSTER_ACTIVITY' : 'DO-LOBSTER-ACTIVITY';
    }

    @EngineeringElement {
        sourceId = "read-unit-placements";
        conceptKind = "action_usage";
    }
    action 'read-unit-placements' : EngineeringAction {
        inout item 'item_DO_MODEL_BUNDLE' : 'DO-MODEL-BUNDLE';
    }

    @EngineeringElement {
        sourceId = "receive-tool-call";
        conceptKind = "action_usage";
    }
    action 'receive-tool-call' : EngineeringAction;

    @EngineeringElement {
        sourceId = "record-acceptance";
        conceptKind = "action_usage";
    }
    action 'record-acceptance' : EngineeringAction;

    @EngineeringElement {
        sourceId = "record-kani";
        conceptKind = "action_usage";
    }
    action 'record-kani' : EngineeringAction {
        inout item 'item_DO_ARCHITECTURE_MODEL' : 'DO-ARCHITECTURE-MODEL';
        inout item 'item_DO_KANI_RUN_RECORD' : 'DO-KANI-RUN-RECORD';
    }

    @EngineeringElement {
        sourceId = "refuse-acceptance";
        conceptKind = "action_usage";
    }
    action 'refuse-acceptance' : EngineeringAction;

    @EngineeringElement {
        sourceId = "regenerate-lock";
        conceptKind = "action_usage";
    }
    action 'regenerate-lock' : EngineeringAction;

    @EngineeringElement {
        sourceId = "reject-requirements-delta";
        conceptKind = "action_usage";
    }
    action 'reject-requirements-delta' : EngineeringAction {
        out item 'output_DO_REQUIREMENTS_DIFF' : 'DO-REQUIREMENTS-DIFF';
    }

    @EngineeringElement {
        sourceId = "reject-tool-call";
        conceptKind = "action_usage";
    }
    action 'reject-tool-call' : EngineeringAction;

    @EngineeringElement {
        sourceId = "render-spec-delta";
        conceptKind = "action_usage";
    }
    action 'render-spec-delta' : EngineeringAction {
        in item 'input_DO_REQUIREMENTS_DOCUMENT' : 'DO-REQUIREMENTS-DOCUMENT';
    }

    @EngineeringElement {
        sourceId = "render-view";
        conceptKind = "action_usage";
    }
    action 'render-view' : EngineeringAction {
        inout item 'item_DO_ARCHITECTURE_MODEL' : 'DO-ARCHITECTURE-MODEL';
        inout item 'item_DO_VIEW_DIAGRAM' : 'DO-VIEW-DIAGRAM';
    }

    @EngineeringElement {
        sourceId = "repin-unchanged-links";
        conceptKind = "action_usage";
    }
    action 'repin-unchanged-links' : EngineeringAction;

    @EngineeringElement {
        sourceId = "replace-requirements";
        conceptKind = "action_usage";
    }
    action 'replace-requirements' : EngineeringAction {
        in item 'input_DO_REQUIREMENTS_DOCUMENT' : 'DO-REQUIREMENTS-DOCUMENT';
    }

    @EngineeringElement {
        sourceId = "replay-flow";
        conceptKind = "action_usage";
    }
    action 'replay-flow' : EngineeringAction {
        inout item 'item_DO_MODEL_BUNDLE' : 'DO-MODEL-BUNDLE';
    }

    @EngineeringElement {
        sourceId = "report-compare-error";
        conceptKind = "action_usage";
    }
    action 'report-compare-error' : EngineeringAction;

    @EngineeringElement {
        sourceId = "report-compose-error";
        conceptKind = "action_usage";
    }
    action 'report-compose-error' : EngineeringAction;

    @EngineeringElement {
        sourceId = "report-diagnostics";
        conceptKind = "action_usage";
    }
    action 'report-diagnostics' : EngineeringAction {
        in item 'input_DO_MODEL_DIAGNOSTICS' : 'DO-MODEL-DIAGNOSTICS';
    }

    @EngineeringElement {
        sourceId = "report-electronics-findings";
        conceptKind = "action_usage";
    }
    action 'report-electronics-findings' : EngineeringAction {
        in item 'input_DO_KICAD_DESIGN' : 'DO-KICAD-DESIGN';
        out item 'output_DO_MODEL_DIAGNOSTICS' : 'DO-MODEL-DIAGNOSTICS';
    }

    @EngineeringElement {
        sourceId = "report-load-error";
        conceptKind = "action_usage";
    }
    action 'report-load-error' : EngineeringAction;

    @EngineeringElement {
        sourceId = "report-lookup-error";
        conceptKind = "action_usage";
    }
    action 'report-lookup-error' : EngineeringAction;

    @EngineeringElement {
        sourceId = "report-module-fetch-failed";
        conceptKind = "action_usage";
    }
    action 'report-module-fetch-failed' : EngineeringAction {
        out item 'output_DO_MODEL_DIAGNOSTICS' : 'DO-MODEL-DIAGNOSTICS';
    }

    @EngineeringElement {
        sourceId = "report-read-error";
        conceptKind = "action_usage";
    }
    action 'report-read-error' : EngineeringAction;

    @EngineeringElement {
        sourceId = "resolve-composition";
        conceptKind = "action_usage";
    }
    action 'resolve-composition' : EngineeringAction {
        inout item 'item_DO_COMPOSITION_RESULT' : 'DO-COMPOSITION-RESULT';
    }

    @EngineeringElement {
        sourceId = "restore-bump-files";
        conceptKind = "action_usage";
    }
    action 'restore-bump-files' : EngineeringAction;

    @EngineeringElement {
        sourceId = "run-check-wrapper";
        conceptKind = "action_usage";
    }
    action 'run-check-wrapper' : EngineeringAction {
        inout item 'item_DO_MODEL_DIAGNOSTICS' : 'DO-MODEL-DIAGNOSTICS';
    }

    @EngineeringElement {
        sourceId = "run-go-toolchain";
        conceptKind = "action_usage";
    }
    action 'run-go-toolchain' : EngineeringAction {
        inout item 'item_DO_MODEL_DIAGNOSTICS' : 'DO-MODEL-DIAGNOSTICS';
    }

    @EngineeringElement {
        sourceId = "run-sysml-toolchain";
        conceptKind = "action_usage";
    }
    action 'run-sysml-toolchain' : EngineeringAction {
        inout item 'item_DO_SYSML_V2_MODEL' : 'DO-SYSML-V2-MODEL';
    }

    @EngineeringElement {
        sourceId = "scan-health";
        conceptKind = "action_usage";
    }
    action 'scan-health' : EngineeringAction {
        inout item 'item_DO_ARCHITECTURE_MODEL' : 'DO-ARCHITECTURE-MODEL';
        inout item 'item_DO_HEALTH_REPORT' : 'DO-HEALTH-REPORT';
    }

    @EngineeringElement {
        sourceId = "scan-source-files";
        conceptKind = "action_usage";
    }
    action 'scan-source-files' : EngineeringAction {
        out item 'output_DO_HEALTH_REPORT' : 'DO-HEALTH-REPORT';
    }

    @EngineeringElement {
        sourceId = "show-links";
        conceptKind = "action_usage";
    }
    action 'show-links' : EngineeringAction;

    @EngineeringElement {
        sourceId = "stage-workspace";
        conceptKind = "action_usage";
    }
    action 'stage-workspace' : EngineeringAction;

    @EngineeringElement {
        sourceId = "sync-workspace";
        conceptKind = "action_usage";
    }
    action 'sync-workspace' : EngineeringAction {
        in item 'input_DO_ARCHITECTURE_MODEL' : 'DO-ARCHITECTURE-MODEL';
    }

    @EngineeringElement {
        sourceId = "use-asciidoc-package";
        conceptKind = "action_usage";
    }
    action 'use-asciidoc-package' : EngineeringAction {
        inout item 'item_DO_MODEL_BUNDLE' : 'DO-MODEL-BUNDLE';
        inout item 'item_DO_ARCHITECTURE_DOCUMENT' : 'DO-ARCHITECTURE-DOCUMENT';
    }

    @EngineeringElement {
        sourceId = "use-codemap-package";
        conceptKind = "action_usage";
    }
    action 'use-codemap-package' : EngineeringAction {
        inout item 'item_DO_MODEL_BUNDLE' : 'DO-MODEL-BUNDLE';
        inout item 'item_DO_CODE_DECLARATIONS' : 'DO-CODE-DECLARATIONS';
    }

    @EngineeringElement {
        sourceId = "use-composition-package";
        conceptKind = "action_usage";
    }
    action 'use-composition-package' : EngineeringAction {
        inout item 'item_DO_COMPOSITION_RESULT' : 'DO-COMPOSITION-RESULT';
    }

    @EngineeringElement {
        sourceId = "use-model-package";
        conceptKind = "action_usage";
    }
    action 'use-model-package' : EngineeringAction {
        inout item 'item_DO_MODEL_BUNDLE' : 'DO-MODEL-BUNDLE';
    }

    @EngineeringElement {
        sourceId = "use-validate-package";
        conceptKind = "action_usage";
    }
    action 'use-validate-package' : EngineeringAction {
        inout item 'item_DO_MODEL_BUNDLE' : 'DO-MODEL-BUNDLE';
        inout item 'item_DO_MODEL_DIAGNOSTICS' : 'DO-MODEL-DIAGNOSTICS';
    }

    @EngineeringElement {
        sourceId = "use-view-package";
        conceptKind = "action_usage";
    }
    action 'use-view-package' : EngineeringAction {
        inout item 'item_DO_MODEL_BUNDLE' : 'DO-MODEL-BUNDLE';
        inout item 'item_DO_VIEW_PROJECTION' : 'DO-VIEW-PROJECTION';
    }

    @EngineeringElement {
        sourceId = "validate-bundle";
        conceptKind = "action_usage";
    }
    action 'validate-bundle' : EngineeringAction {
        inout item 'item_DO_MODEL_BUNDLE' : 'DO-MODEL-BUNDLE';
        inout item 'item_DO_MODEL_DIAGNOSTICS' : 'DO-MODEL-DIAGNOSTICS';
    }

    @EngineeringElement {
        sourceId = "validate-examples";
        conceptKind = "action_usage";
    }
    action 'validate-examples' : EngineeringAction {
        in item 'input_DO_ARCHITECTURE_MODEL' : 'DO-ARCHITECTURE-MODEL';
    }

    @EngineeringElement {
        sourceId = "validate-model";
        conceptKind = "action_usage";
    }
    action 'validate-model' : EngineeringAction {
        in item 'input_architecture_update' : EngineeringItem;
    }

    @EngineeringElement {
        sourceId = "validate-open-otm-json";
        conceptKind = "action_usage";
    }
    action 'validate-open-otm-json' : EngineeringAction {
        inout item 'item_DO_OPEN_OTM_JSON' : 'DO-OPEN-OTM-JSON';
    }

    @EngineeringElement {
        sourceId = "validate-requirements-candidate";
        conceptKind = "action_usage";
    }
    action 'validate-requirements-candidate' : EngineeringAction {
        in item 'input_DO_REQUIREMENTS_DOCUMENT' : 'DO-REQUIREMENTS-DOCUMENT';
        in item 'input_DO_ARCHITECTURE_MODEL' : 'DO-ARCHITECTURE-MODEL';
    }

    @EngineeringElement {
        sourceId = "validate-structurizr-dsl";
        conceptKind = "action_usage";
    }
    action 'validate-structurizr-dsl' : EngineeringAction {
        inout item 'item_DO_STRUCTURIZR_DSL' : 'DO-STRUCTURIZR-DSL';
    }

    @EngineeringElement {
        sourceId = "validate-threat-dragon-json";
        conceptKind = "action_usage";
    }
    action 'validate-threat-dragon-json' : EngineeringAction {
        inout item 'item_DO_THREAT_DRAGON_JSON' : 'DO-THREAT-DRAGON-JSON';
    }

    @EngineeringElement {
        sourceId = "validate-trlc-requirements";
        conceptKind = "action_usage";
    }
    action 'validate-trlc-requirements' : EngineeringAction {
        inout item 'item_DO_TRLC_REQUIREMENTS' : 'DO-TRLC-REQUIREMENTS';
    }

    @EngineeringElement {
        sourceId = "write-electronics-outputs";
        conceptKind = "action_usage";
    }
    action 'write-electronics-outputs' : EngineeringAction {
        in item 'input_DO_ARCHITECTURE_MODEL' : 'DO-ARCHITECTURE-MODEL';
        in item 'input_DO_KICAD_DESIGN' : 'DO-KICAD-DESIGN';
        out item 'output_DO_KICAD_DESIGN' : 'DO-KICAD-DESIGN';
    }

    @EngineeringElement {
        sourceId = "write-trace-matrix";
        conceptKind = "action_usage";
    }
    action 'write-trace-matrix' : EngineeringAction {
        inout item 'item_DO_ARCHITECTURE_MODEL' : 'DO-ARCHITECTURE-MODEL';
        inout item 'item_DO_TRACE_MATRIX' : 'DO-TRACE-MATRIX';
    }

    @EngineeringRelationship {
        sourceId = "REL-009014C891006544";
        conceptKind = "transfer";
        relationshipKind = "step_transfer";
    }
    part def 'REL-009014C891006544-context' {
        part 'ACT-IMPLEMENTATION-ENGINEER' : EngineeringPart { port pOut : EngineeringPort; }
        part 'FU-LOBSTER-EXPORTER' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-009014C891006544' from 'ACT-IMPLEMENTATION-ENGINEER'.pOut to 'FU-LOBSTER-EXPORTER'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-01A907C5186262EC";
        conceptKind = "verification";
        relationshipKind = "verifies";
    }
    verification 'REL-01A907C5186262EC' : EngineeringVerification {
        subject 'VER-LINK-REVIEW-RECORD' : EngineeringItem;
        objective 'CTRL-LINK-REVIEW-RECORD' : EngineeringRequirement;
    }

    @EngineeringRelationship {
        sourceId = "REL-03073F9F7200FA20";
        conceptKind = "transfer";
        relationshipKind = "step_transfer";
    }
    part def 'REL-03073F9F7200FA20-context' {
        part 'ACT-IMPLEMENTATION-ENGINEER' : EngineeringPart { port pOut : EngineeringPort; }
        part 'FU-NAF-EXPORTER' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-03073F9F7200FA20' from 'ACT-IMPLEMENTATION-ENGINEER'.pOut to 'FU-NAF-EXPORTER'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-03226B4671F53490";
        conceptKind = "transfer";
        relationshipKind = "step_transfer";
    }
    part def 'REL-03226B4671F53490-context' {
        part 'FU-CLI-ORCHESTRATION' : EngineeringPart { port pOut : EngineeringPort; }
        part 'REF-OPEN-OTM-SCHEMA' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-03226B4671F53490' from 'FU-CLI-ORCHESTRATION'.pOut to 'REF-OPEN-OTM-SCHEMA'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-039B5449714DB902";
        conceptKind = "transfer";
        relationshipKind = "step_transfer";
    }
    part def 'REL-039B5449714DB902-context' {
        part 'ACT-IMPLEMENTATION-ENGINEER' : EngineeringPart { port pOut : EngineeringPort; }
        part 'FU-QUINT-EXPORTER' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-039B5449714DB902' from 'ACT-IMPLEMENTATION-ENGINEER'.pOut to 'FU-QUINT-EXPORTER'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-045CC32FBF47B199";
        conceptKind = "succession";
        relationshipKind = "flow_error";
    }
    succession 'REL-045CC32FBF47B199' first 'list-code-declarations' then 'report-lookup-error';

    @EngineeringRelationship {
        sourceId = "REL-04788BA441F1EB08";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-04788BA441F1EB08' from 'replay-flow' to 'FU-MODEL-LOADER';

    @EngineeringRelationship {
        sourceId = "REL-0496C49FE2EC209E";
        conceptKind = "dependency";
        relationshipKind = "depends_on";
    }
    dependency 'REL-0496C49FE2EC209E' from 'FU-SYSML-EXPORTER' to 'IF-SYSML-V2-TOOLCHAIN-CLI';

    @EngineeringRelationship {
        sourceId = "REL-04AC4DD563B4B4FC";
        conceptKind = "transfer";
        relationshipKind = "writes";
    }
    part def 'REL-04AC4DD563B4B4FC-context' {
        part 'FU-MODEL-LOADER' : EngineeringPart { port pOut : EngineeringPort; }
        part 'DO-MODEL-DIFF' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-04AC4DD563B4B4FC' from 'FU-MODEL-LOADER'.pOut to 'DO-MODEL-DIFF'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-04BC8561B0A5601C";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-04BC8561B0A5601C' from 'use-view-package' to 'FU-VIEW-PROJECTION';

    @EngineeringRelationship {
        sourceId = "REL-04DA474F700F1375";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-04DA474F700F1375' from 'find-code-definitions' to 'FU-CODEMAP-INFERENCE';

    @EngineeringRelationship {
        sourceId = "REL-04F4A20F9A87A948";
        conceptKind = "engineering_extension";
        relationshipKind = "mitigated_by";
    }
    dependency 'REL-04F4A20F9A87A948' from 'AV-PATH-TRAVERSAL-IN-MCP' to 'CTRL-STRICT-MCP-INPUT-SCHEMA';

    @EngineeringRelationship {
        sourceId = "REL-05AE0B6BDDB7D980";
        conceptKind = "succession";
        relationshipKind = "flow_next";
    }
    succession 'REL-05AE0B6BDDB7D980' first 'sync-workspace' then 'stage-workspace';

    @EngineeringRelationship {
        sourceId = "REL-062767D070A73B8B";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-062767D070A73B8B' from 'build-trace-matrix' to 'FU-ALLOCATION-TRACE';

    @EngineeringRelationship {
        sourceId = "REL-06906B645E55644A";
        conceptKind = "transfer";
        relationshipKind = "step_transfer";
    }
    part def 'REL-06906B645E55644A-context' {
        part 'ACT-IMPLEMENTATION-ENGINEER' : EngineeringPart { port pOut : EngineeringPort; }
        part 'FU-AIRBORNE-ASSURANCE-EXPORTER' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-06906B645E55644A' from 'ACT-IMPLEMENTATION-ENGINEER'.pOut to 'FU-AIRBORNE-ASSURANCE-EXPORTER'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-0730347434A15A3C";
        conceptKind = "dependency";
        relationshipKind = "depends_on";
    }
    dependency 'REL-0730347434A15A3C' from 'FU-NAF-EXPORTER' to 'IF-GO-PKG-VIEW';

    @EngineeringRelationship {
        sourceId = "REL-0893DE78A51F8BA1";
        conceptKind = "succession";
        relationshipKind = "flow_next";
    }
    succession 'REL-0893DE78A51F8BA1' first 'show-links' then 'check-acceptance';

    @EngineeringRelationship {
        sourceId = "REL-08B2B67BC984176C";
        conceptKind = "transfer";
        relationshipKind = "flow_transfer";
    }
    part def 'REL-08B2B67BC984176C-context' {
        part 'ACT-IMPLEMENTATION-ENGINEER' : EngineeringPart { port pOut : EngineeringPort; }
        part 'FU-CODE-HEALTH' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-08B2B67BC984176C' from 'ACT-IMPLEMENTATION-ENGINEER'.pOut to 'FU-CODE-HEALTH'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-0BC01C9171549ED5";
        conceptKind = "succession";
        relationshipKind = "flow_next";
    }
    succession 'REL-0BC01C9171549ED5' first 'regenerate-lock' then 'evaluate-bumped-links';

    @EngineeringRelationship {
        sourceId = "REL-0C4628AB30776F77";
        conceptKind = "succession";
        relationshipKind = "flow_next";
    }
    succession 'REL-0C4628AB30776F77' first 'receive-tool-call' then 'check-arguments';

    @EngineeringRelationship {
        sourceId = "REL-0C6062165CCCA01A";
        conceptKind = "succession";
        relationshipKind = "flow_error";
    }
    succession 'REL-0C6062165CCCA01A' first 'receive-tool-call' then 'reject-tool-call';

    @EngineeringRelationship {
        sourceId = "REL-0CF55DF1BD2B0584";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-0CF55DF1BD2B0584' from 'export-gemara' to 'FU-GEMARA-EXPORTER';

    @EngineeringRelationship {
        sourceId = "REL-0E9AC4B59A88F112";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-0E9AC4B59A88F112' from 'fail-validation' to 'FU-VALIDATION-ENGINE';

    @EngineeringRelationship {
        sourceId = "REL-0EC356B29F38C879";
        conceptKind = "succession";
        relationshipKind = "flow_error";
    }
    succession 'REL-0EC356B29F38C879' first 'load-model-documents' then 'report-load-error';

    @EngineeringRelationship {
        sourceId = "REL-0EF5E18BFDDA3F67";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-0EF5E18BFDDA3F67' from 'scan-health' to 'FU-CODE-HEALTH';

    @EngineeringRelationship {
        sourceId = "REL-105B50F10426F2E1";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-105B50F10426F2E1' from 'export-airborne' to 'FU-AIRBORNE-ASSURANCE-EXPORTER';

    @EngineeringRelationship {
        sourceId = "REL-14A8527C3C1658DF";
        conceptKind = "transfer";
        relationshipKind = "flow_transfer";
    }
    part def 'REL-14A8527C3C1658DF-context' {
        part 'ACT-IMPLEMENTATION-ENGINEER' : EngineeringPart { port pOut : EngineeringPort; }
        part 'FU-MODEL-CHANGE' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-14A8527C3C1658DF' from 'ACT-IMPLEMENTATION-ENGINEER'.pOut to 'FU-MODEL-CHANGE'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-16497D7DAC509EA9";
        conceptKind = "succession";
        relationshipKind = "flow_next";
    }
    succession 'REL-16497D7DAC509EA9' first 'read-contract-items' then 'evaluate-links';

    @EngineeringRelationship {
        sourceId = "REL-1784BA4DB4090CCA";
        conceptKind = "dependency";
        relationshipKind = "interacts_with";
    }
    dependency 'REL-1784BA4DB4090CCA' from 'ACT-ARCHITECTURE-AUTHOR' to 'IF-CLI-ENGWS';

    @EngineeringRelationship {
        sourceId = "REL-18E0EF8A1F282A63";
        conceptKind = "dependency";
        relationshipKind = "interacts_with";
    }
    dependency 'REL-18E0EF8A1F282A63' from 'ACT-IMPLEMENTATION-ENGINEER' to 'IF-CLI-ENGWS';

    @EngineeringRelationship {
        sourceId = "REL-19523EB810526624";
        conceptKind = "transfer";
        relationshipKind = "flow_transfer";
    }
    part def 'REL-19523EB810526624-context' {
        part 'ACT-IMPLEMENTATION-ENGINEER' : EngineeringPart { port pOut : EngineeringPort; }
        part 'FU-CLI-ORCHESTRATION' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-19523EB810526624' from 'ACT-IMPLEMENTATION-ENGINEER'.pOut to 'FU-CLI-ORCHESTRATION'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-19CBAAE2BAFF9C19";
        conceptKind = "dependency";
        relationshipKind = "depends_on";
    }
    dependency 'REL-19CBAAE2BAFF9C19' from 'FU-QUINT-EXPORTER' to 'IF-GO-PKG-MODEL';

    @EngineeringRelationship {
        sourceId = "REL-1A28462E36D65240";
        conceptKind = "transfer";
        relationshipKind = "step_transfer";
    }
    part def 'REL-1A28462E36D65240-context' {
        part 'FU-CLI-ORCHESTRATION' : EngineeringPart { port pOut : EngineeringPort; }
        part 'FU-MODEL-LOADER' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-1A28462E36D65240' from 'FU-CLI-ORCHESTRATION'.pOut to 'FU-MODEL-LOADER'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-1A5AEBDD1C324C91";
        conceptKind = "transfer";
        relationshipKind = "flow_transfer";
    }
    part def 'REL-1A5AEBDD1C324C91-context' {
        part 'ACT-GO-CONSUMER' : EngineeringPart { port pOut : EngineeringPort; }
        part 'FU-SYSTEM-COMPOSITION' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-1A5AEBDD1C324C91' from 'ACT-GO-CONSUMER'.pOut to 'FU-SYSTEM-COMPOSITION'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-1A999986F017F7E0";
        conceptKind = "verification";
        relationshipKind = "verifies";
    }
    verification 'REL-1A999986F017F7E0' : EngineeringVerification {
        subject 'VER-FINGERPRINT-COVERAGE' : EngineeringItem;
        objective 'CTRL-FINGERPRINT-COVERAGE' : EngineeringRequirement;
    }

    @EngineeringRelationship {
        sourceId = "REL-1AF366E2525D418B";
        conceptKind = "engineering_extension";
        relationshipKind = "bounded_by";
    }
    dependency 'REL-1AF366E2525D418B' from 'FU-QUINT-EXPORTER' to 'TB-EXTERNAL-VALIDATION-TOOLS';

    @EngineeringRelationship {
        sourceId = "REL-1B448352F7DFCECA";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-1B448352F7DFCECA' from 'refuse-acceptance' to 'FU-CLI-ORCHESTRATION';

    @EngineeringRelationship {
        sourceId = "REL-1BDAB82D529565DF";
        conceptKind = "transfer";
        relationshipKind = "writes";
    }
    part def 'REL-1BDAB82D529565DF-context' {
        part 'FU-SYSTEM-COMPOSITION' : EngineeringPart { port pOut : EngineeringPort; }
        part 'DO-LINK-USE' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-1BDAB82D529565DF' from 'FU-SYSTEM-COMPOSITION'.pOut to 'DO-LINK-USE'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-1BDD57779D613CA0";
        conceptKind = "dependency";
        relationshipKind = "depends_on";
    }
    dependency 'REL-1BDD57779D613CA0' from 'FU-SYSTEM-COMPOSITION' to 'IF-CUE-OCI-REGISTRY-API';

    @EngineeringRelationship {
        sourceId = "REL-1BFFB46403BCFBF9";
        conceptKind = "transfer";
        relationshipKind = "writes";
    }
    part def 'REL-1BFFB46403BCFBF9-context' {
        part 'FU-ALLOCATION-TRACE' : EngineeringPart { port pOut : EngineeringPort; }
        part 'DO-TRACE-MATRIX' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-1BFFB46403BCFBF9' from 'FU-ALLOCATION-TRACE'.pOut to 'DO-TRACE-MATRIX'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-1DF7B8675269FA1B";
        conceptKind = "engineering_extension";
        relationshipKind = "bounded_by";
    }
    dependency 'REL-1DF7B8675269FA1B' from 'FU-MCP-SERVER' to 'TB-REPO-WORKSPACE';

    @EngineeringRelationship {
        sourceId = "REL-1F66CE721C2ED103";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-1F66CE721C2ED103' from 'record-acceptance' to 'FU-CLI-ORCHESTRATION';

    @EngineeringRelationship {
        sourceId = "REL-1F8102BCF3928B36";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-1F8102BCF3928B36' from 'use-codemap-package' to 'FU-CODEMAP-INFERENCE';

    @EngineeringRelationship {
        sourceId = "REL-1F8E3D9EAE57C380";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-1F8E3D9EAE57C380' from 'read-lobster-activity' to 'REF-LOBSTER-TOOLCHAIN';

    @EngineeringRelationship {
        sourceId = "REL-20134F85C55B3B32";
        conceptKind = "transfer";
        relationshipKind = "flow_transfer";
    }
    part def 'REL-20134F85C55B3B32-context' {
        part 'ACT-CI-PIPELINE' : EngineeringPart { port pOut : EngineeringPort; }
        part 'FU-CLI-ORCHESTRATION' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-20134F85C55B3B32' from 'ACT-CI-PIPELINE'.pOut to 'FU-CLI-ORCHESTRATION'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-213C9AC1C9F619CF";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-213C9AC1C9F619CF' from 'export-sysml' to 'FU-SYSML-EXPORTER';

    @EngineeringRelationship {
        sourceId = "REL-2180C452E7CCA478";
        conceptKind = "transfer";
        relationshipKind = "writes";
    }
    part def 'REL-2180C452E7CCA478-context' {
        part 'FU-NAF-EXPORTER' : EngineeringPart { port pOut : EngineeringPort; }
        part 'DO-NAF-V4-ARCHITECTURE' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-2180C452E7CCA478' from 'FU-NAF-EXPORTER'.pOut to 'DO-NAF-V4-ARCHITECTURE'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-234DA607E76F9887";
        conceptKind = "transfer";
        relationshipKind = "step_transfer";
    }
    part def 'REL-234DA607E76F9887-context' {
        part 'ACT-IMPLEMENTATION-ENGINEER' : EngineeringPart { port pOut : EngineeringPort; }
        part 'FU-VIEW-PROJECTION' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-234DA607E76F9887' from 'ACT-IMPLEMENTATION-ENGINEER'.pOut to 'FU-VIEW-PROJECTION'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-235F37D6BCA7B768";
        conceptKind = "transfer";
        relationshipKind = "writes";
    }
    part def 'REL-235F37D6BCA7B768-context' {
        part 'FU-MODEL-LOADER' : EngineeringPart { port pOut : EngineeringPort; }
        part 'DO-ENTITY-INDEX' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-235F37D6BCA7B768' from 'FU-MODEL-LOADER'.pOut to 'DO-ENTITY-INDEX'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-23C8B50E1C1F5341";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-23C8B50E1C1F5341' from 'load-model-documents' to 'FU-MODEL-LOADER';

    @EngineeringRelationship {
        sourceId = "REL-23CD0FEB44C09585";
        conceptKind = "dependency";
        relationshipKind = "interacts_with";
    }
    dependency 'REL-23CD0FEB44C09585' from 'ACT-COMPLIANCE-ENGINEER' to 'IF-CLI-ENGOSCAL';

    @EngineeringRelationship {
        sourceId = "REL-24300586EA2F3999";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-24300586EA2F3999' from 'project-process' to 'FU-PROCESS-EXPORTER';

    @EngineeringRelationship {
        sourceId = "REL-24FE6A95688598D4";
        conceptKind = "dependency";
        relationshipKind = "depends_on";
    }
    dependency 'REL-24FE6A95688598D4' from 'FU-MODEL-CHANGE' to 'IF-GO-PKG-VALIDATE';

    @EngineeringRelationship {
        sourceId = "REL-258C0AF7BCCCE854";
        conceptKind = "engineering_extension";
        relationshipKind = "bounded_by";
    }
    dependency 'REL-258C0AF7BCCCE854' from 'FU-LOBSTER-EXPORTER' to 'TB-EXTERNAL-VALIDATION-TOOLS';

    @EngineeringRelationship {
        sourceId = "REL-25F0590AC1010192";
        conceptKind = "succession";
        relationshipKind = "flow_next";
    }
    succession 'REL-25F0590AC1010192' first 'edit-model' then 'validate-model';

    @EngineeringRelationship {
        sourceId = "REL-27AEE062C77A66EF";
        conceptKind = "succession";
        relationshipKind = "flow_next";
    }
    succession 'REL-27AEE062C77A66EF' first 'check-model' then 'report-diagnostics';

    @EngineeringRelationship {
        sourceId = "REL-27C2DBE1A2CE963F";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-27C2DBE1A2CE963F' from 'use-model-package' to 'FU-MODEL-LOADER';

    @EngineeringRelationship {
        sourceId = "REL-283401A597880F01";
        conceptKind = "succession";
        relationshipKind = "flow_next";
    }
    succession 'REL-283401A597880F01' first 'list-code-declarations' then 'find-code-definitions';

    @EngineeringRelationship {
        sourceId = "REL-294F44453C30CCB3";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-294F44453C30CCB3' from 'use-composition-package' to 'FU-SYSTEM-COMPOSITION';

    @EngineeringRelationship {
        sourceId = "REL-29ABE04028602533";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-29ABE04028602533' from 'diff-models' to 'FU-MODEL-LOADER';

    @EngineeringRelationship {
        sourceId = "REL-29AF460CA9DCB353";
        conceptKind = "transfer";
        relationshipKind = "writes";
    }
    part def 'REL-29AF460CA9DCB353-context' {
        part 'FU-ALLOCATION-TRACE' : EngineeringPart { port pOut : EngineeringPort; }
        part 'DO-CONTRACT-ITEMS' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-29AF460CA9DCB353' from 'FU-ALLOCATION-TRACE'.pOut to 'DO-CONTRACT-ITEMS'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-2A5510B6345D819F";
        conceptKind = "allocation";
        relationshipKind = "deployed_to";
    }
    part def 'REL-2A5510B6345D819F-context' {
        part 'FU-CLI-ORCHESTRATION' : EngineeringPart;
        part 'DEP-CI-PIPELINE' : EngineeringPart;
        allocation 'REL-2A5510B6345D819F' allocate 'FU-CLI-ORCHESTRATION' to 'DEP-CI-PIPELINE';
    }

    @EngineeringRelationship {
        sourceId = "REL-2ACF6D6AD5001122";
        conceptKind = "transfer";
        relationshipKind = "step_transfer";
    }
    part def 'REL-2ACF6D6AD5001122-context' {
        part 'ACT-IMPLEMENTATION-ENGINEER' : EngineeringPart { port pOut : EngineeringPort; }
        part 'FU-PROCESS-EXPORTER' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-2ACF6D6AD5001122' from 'ACT-IMPLEMENTATION-ENGINEER'.pOut to 'FU-PROCESS-EXPORTER'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-2AEB188DC97B1888";
        conceptKind = "verification";
        relationshipKind = "verifies";
    }
    verification 'REL-2AEB188DC97B1888' : EngineeringVerification {
        subject 'VER-CHILD-USER-NONDISCLOSURE' : EngineeringItem;
        objective 'CTRL-CHILD-USER-NONDISCLOSURE' : EngineeringRequirement;
    }

    @EngineeringRelationship {
        sourceId = "REL-2C1233E92CA89E3D";
        conceptKind = "transfer";
        relationshipKind = "step_transfer";
    }
    part def 'REL-2C1233E92CA89E3D-context' {
        part 'ACT-GO-CONSUMER' : EngineeringPart { port pOut : EngineeringPort; }
        part 'FU-SYSTEM-COMPOSITION' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-2C1233E92CA89E3D' from 'ACT-GO-CONSUMER'.pOut to 'FU-SYSTEM-COMPOSITION'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-2D2A6E87570B08D0";
        conceptKind = "succession";
        relationshipKind = "flow_next";
    }
    succession 'REL-2D2A6E87570B08D0' first 'read-unit-placements' then 'replay-flow';

    @EngineeringRelationship {
        sourceId = "REL-2EAD296790C31C25";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-2EAD296790C31C25' from 'load-requirements-delta' to 'FU-MODEL-CHANGE';

    @EngineeringRelationship {
        sourceId = "REL-2FA99E391022B5E4";
        conceptKind = "succession";
        relationshipKind = "flow_error";
    }
    succession 'REL-2FA99E391022B5E4' first 'pin-version' then 'restore-bump-files';

    @EngineeringRelationship {
        sourceId = "REL-2FFB98E425EDD389";
        conceptKind = "transfer";
        relationshipKind = "writes";
    }
    part def 'REL-2FFB98E425EDD389-context' {
        part 'FU-CODEMAP-INFERENCE' : EngineeringPart { port pOut : EngineeringPort; }
        part 'DO-CODE-DECLARATIONS' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-2FFB98E425EDD389' from 'FU-CODEMAP-INFERENCE'.pOut to 'DO-CODE-DECLARATIONS'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-33A257E5FF509B55";
        conceptKind = "transfer";
        relationshipKind = "reads";
    }
    part def 'REL-33A257E5FF509B55-context' {
        part 'FU-MODEL-CHANGE' : EngineeringPart { port pOut : EngineeringPort; }
        part 'DO-REQUIREMENTS-DELTA' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-33A257E5FF509B55' from 'FU-MODEL-CHANGE'.pOut to 'DO-REQUIREMENTS-DELTA'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-3605D7D6ACD767E9";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-3605D7D6ACD767E9' from 'regenerate-lock' to 'FU-SYSTEM-COMPOSITION';

    @EngineeringRelationship {
        sourceId = "REL-37841F779720279A";
        conceptKind = "transfer";
        relationshipKind = "writes";
    }
    part def 'REL-37841F779720279A-context' {
        part 'FU-VALIDATION-ENGINE' : EngineeringPart { port pOut : EngineeringPort; }
        part 'DO-CATALOG-USAGE' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-37841F779720279A' from 'FU-VALIDATION-ENGINE'.pOut to 'DO-CATALOG-USAGE'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-384F26F2610A28FA";
        conceptKind = "succession";
        relationshipKind = "flow_error";
    }
    succession 'REL-384F26F2610A28FA' first 'build-revision-index' then 'report-compare-error';

    @EngineeringRelationship {
        sourceId = "REL-38D2B6208B0DBBA9";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-38D2B6208B0DBBA9' from 'pin-version' to 'FU-CLI-ORCHESTRATION';

    @EngineeringRelationship {
        sourceId = "REL-398D64E02C0AAA33";
        conceptKind = "succession";
        relationshipKind = "flow_next";
    }
    succession 'REL-398D64E02C0AAA33' first 'validate-bundle' then 'build-entity-index';

    @EngineeringRelationship {
        sourceId = "REL-39998605A12C2B2A";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-39998605A12C2B2A' from 'read-catalog-usage' to 'FU-VALIDATION-ENGINE';

    @EngineeringRelationship {
        sourceId = "REL-3A30D7C94E6939CE";
        conceptKind = "succession";
        relationshipKind = "flow_error";
    }
    succession 'REL-3A30D7C94E6939CE' first 'record-acceptance' then 'refuse-acceptance';

    @EngineeringRelationship {
        sourceId = "REL-3A9F16464C64A59F";
        conceptKind = "verification";
        relationshipKind = "verifies";
    }
    verification 'REL-3A9F16464C64A59F' : EngineeringVerification {
        subject 'VER-REPO-LOCAL-WRITES' : EngineeringItem;
        objective 'CTRL-REPO-LOCAL-WRITES' : EngineeringRequirement;
    }

    @EngineeringRelationship {
        sourceId = "REL-3ABE07789F9FF7EB";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-3ABE07789F9FF7EB' from 'report-read-error' to 'ACT-GO-CONSUMER';

    @EngineeringRelationship {
        sourceId = "REL-3B83B5944AAEED5B";
        conceptKind = "transfer";
        relationshipKind = "step_transfer";
    }
    part def 'REL-3B83B5944AAEED5B-context' {
        part 'FU-MCP-SERVER' : EngineeringPart { port pOut : EngineeringPort; }
        part 'ACT-AI-AGENT' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-3B83B5944AAEED5B' from 'FU-MCP-SERVER'.pOut to 'ACT-AI-AGENT'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-3BF7E97CEC16B15C";
        conceptKind = "transfer";
        relationshipKind = "step_transfer";
    }
    part def 'REL-3BF7E97CEC16B15C-context' {
        part 'ACT-GO-CONSUMER' : EngineeringPart { port pOut : EngineeringPort; }
        part 'FU-SYSTEM-COMPOSITION' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-3BF7E97CEC16B15C' from 'ACT-GO-CONSUMER'.pOut to 'FU-SYSTEM-COMPOSITION'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-3C616E2F830F96D0";
        conceptKind = "transfer";
        relationshipKind = "step_transfer";
    }
    part def 'REL-3C616E2F830F96D0-context' {
        part 'ACT-GO-CONSUMER' : EngineeringPart { port pOut : EngineeringPort; }
        part 'FU-ALLOCATION-TRACE' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-3C616E2F830F96D0' from 'ACT-GO-CONSUMER'.pOut to 'FU-ALLOCATION-TRACE'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-3E33EA7E80D13835";
        conceptKind = "succession";
        relationshipKind = "flow_next";
    }
    succession 'REL-3E33EA7E80D13835' first 'validate-requirements-candidate' then 'replace-requirements';

    @EngineeringRelationship {
        sourceId = "REL-3E61C48482B21FDD";
        conceptKind = "succession";
        relationshipKind = "flow_error";
    }
    succession 'REL-3E61C48482B21FDD' first 'load-bundle' then 'report-read-error';

    @EngineeringRelationship {
        sourceId = "REL-3F491E923AE40286";
        conceptKind = "dependency";
        relationshipKind = "depends_on";
    }
    dependency 'REL-3F491E923AE40286' from 'FU-CLI-ORCHESTRATION' to 'IF-GO-PKG-MODEL';

    @EngineeringRelationship {
        sourceId = "REL-41611DCF8363B2A8";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-41611DCF8363B2A8' from 'check-acceptance' to 'FU-ALLOCATION-TRACE';

    @EngineeringRelationship {
        sourceId = "REL-4193FF7666525853";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-4193FF7666525853' from 'validate-trlc-requirements' to 'REF-TRLC-TOOLCHAIN';

    @EngineeringRelationship {
        sourceId = "REL-421CC0B05DC0502A";
        conceptKind = "transfer";
        relationshipKind = "writes";
    }
    part def 'REL-421CC0B05DC0502A-context' {
        part 'FU-MCP-SERVER' : EngineeringPart { port pOut : EngineeringPort; }
        part 'DO-MODEL-AUTHORING-CONTRACT' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-421CC0B05DC0502A' from 'FU-MCP-SERVER'.pOut to 'DO-MODEL-AUTHORING-CONTRACT'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-430D193FBCBE3DF6";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-430D193FBCBE3DF6' from 'report-diagnostics' to 'ACT-IMPLEMENTATION-ENGINEER';

    @EngineeringRelationship {
        sourceId = "REL-4369AB7B3F8A8623";
        conceptKind = "dependency";
        relationshipKind = "interacts_with";
    }
    dependency 'REL-4369AB7B3F8A8623' from 'ACT-CI-PIPELINE' to 'IF-CLI-ENGWS';

    @EngineeringRelationship {
        sourceId = "REL-43718C28B6D7F647";
        conceptKind = "transfer";
        relationshipKind = "writes";
    }
    part def 'REL-43718C28B6D7F647-context' {
        part 'FU-MODEL-CHANGE' : EngineeringPart { port pOut : EngineeringPort; }
        part 'DO-REQUIREMENTS-DIFF' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-43718C28B6D7F647' from 'FU-MODEL-CHANGE'.pOut to 'DO-REQUIREMENTS-DIFF'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-44F1CC1DBF28232F";
        conceptKind = "verification";
        relationshipKind = "verifies";
    }
    verification 'REL-44F1CC1DBF28232F' : EngineeringVerification {
        subject 'VER-ARTIFACT-SCAN-BOUNDS' : EngineeringItem;
        objective 'CTRL-ARTIFACT-SCAN-BOUNDS' : EngineeringRequirement;
    }

    @EngineeringRelationship {
        sourceId = "REL-4672CF188E6130EB";
        conceptKind = "succession";
        relationshipKind = "flow_next";
    }
    succession 'REL-4672CF188E6130EB' first 'generate-artifacts' then 'publish-artifacts';

    @EngineeringRelationship {
        sourceId = "REL-46D9FA69B5CC6293";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-46D9FA69B5CC6293' from 'load-bundle' to 'FU-MODEL-LOADER';

    @EngineeringRelationship {
        sourceId = "REL-48089B20C8B08D3E";
        conceptKind = "succession";
        relationshipKind = "flow_next";
    }
    succession 'REL-48089B20C8B08D3E' first 'validate-model' then 'generate-artifacts';

    @EngineeringRelationship {
        sourceId = "REL-481EF666C80CE1FD";
        conceptKind = "transfer";
        relationshipKind = "step_transfer";
    }
    part def 'REL-481EF666C80CE1FD-context' {
        part 'FU-CLI-ORCHESTRATION' : EngineeringPart { port pOut : EngineeringPort; }
        part 'FU-ASCIIDOC-GENERATOR' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-481EF666C80CE1FD' from 'FU-CLI-ORCHESTRATION'.pOut to 'FU-ASCIIDOC-GENERATOR'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-4950A3CAF0CD530C";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-4950A3CAF0CD530C' from 'render-view' to 'FU-VIEW-PROJECTION';

    @EngineeringRelationship {
        sourceId = "REL-498D726E0596A60E";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-498D726E0596A60E' from 'export-trlc' to 'FU-TRLC-EXPORTER';

    @EngineeringRelationship {
        sourceId = "REL-49A4B6D2D8B373AD";
        conceptKind = "succession";
        relationshipKind = "flow_next";
    }
    succession 'REL-49A4B6D2D8B373AD' first 'pin-version' then 'regenerate-lock';

    @EngineeringRelationship {
        sourceId = "REL-4B995420ADBC7581";
        conceptKind = "transfer";
        relationshipKind = "reads";
    }
    part def 'REL-4B995420ADBC7581-context' {
        part 'FU-SYSML-EXPORTER' : EngineeringPart { port pOut : EngineeringPort; }
        part 'DO-SYSML-V2-METAMODEL' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-4B995420ADBC7581' from 'FU-SYSML-EXPORTER'.pOut to 'DO-SYSML-V2-METAMODEL'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-4E21742D2FB84467";
        conceptKind = "succession";
        relationshipKind = "flow_error";
    }
    succession 'REL-4E21742D2FB84467' first 'regenerate-lock' then 'restore-bump-files';

    @EngineeringRelationship {
        sourceId = "REL-4E93BAD6FCDAC1E2";
        conceptKind = "succession";
        relationshipKind = "flow_error";
    }
    succession 'REL-4E93BAD6FCDAC1E2' first 'evaluate-bumped-links' then 'restore-bump-files';

    @EngineeringRelationship {
        sourceId = "REL-4F1A97CB3EA472DC";
        conceptKind = "transfer";
        relationshipKind = "writes";
    }
    part def 'REL-4F1A97CB3EA472DC-context' {
        part 'FU-SYSML-EXPORTER' : EngineeringPart { port pOut : EngineeringPort; }
        part 'DO-SYSML-V2-MODEL' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-4F1A97CB3EA472DC' from 'FU-SYSML-EXPORTER'.pOut to 'DO-SYSML-V2-MODEL'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-4F88E063D8AB0F45";
        conceptKind = "dependency";
        relationshipKind = "depends_on";
    }
    dependency 'REL-4F88E063D8AB0F45' from 'FU-CLI-ORCHESTRATION' to 'IF-GO-TOOLCHAIN-CLI';

    @EngineeringRelationship {
        sourceId = "REL-4F93B63161DC218D";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-4F93B63161DC218D' from 'read-electronics-sources' to 'FU-ELECTRONICS-CHECKS';

    @EngineeringRelationship {
        sourceId = "REL-4FF77277CA72D599";
        conceptKind = "engineering_extension";
        relationshipKind = "bounded_by";
    }
    dependency 'REL-4FF77277CA72D599' from 'FU-CODEMAP-INFERENCE' to 'TB-REPO-WORKSPACE';

    @EngineeringRelationship {
        sourceId = "REL-50717B80A3DC822B";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-50717B80A3DC822B' from 'evaluate-links' to 'FU-ALLOCATION-TRACE';

    @EngineeringRelationship {
        sourceId = "REL-5077D57BDF36E762";
        conceptKind = "transfer";
        relationshipKind = "step_transfer";
    }
    part def 'REL-5077D57BDF36E762-context' {
        part 'ACT-GO-CONSUMER' : EngineeringPart { port pOut : EngineeringPort; }
        part 'FU-PROCESS-EXPORTER' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-5077D57BDF36E762' from 'ACT-GO-CONSUMER'.pOut to 'FU-PROCESS-EXPORTER'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-51B543A60F0122B0";
        conceptKind = "transfer";
        relationshipKind = "flow_transfer";
    }
    part def 'REL-51B543A60F0122B0-context' {
        part 'ACT-ARCHITECTURE-AUTHOR' : EngineeringPart { port pOut : EngineeringPort; }
        part 'FU-CLI-ORCHESTRATION' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-51B543A60F0122B0' from 'ACT-ARCHITECTURE-AUTHOR'.pOut to 'FU-CLI-ORCHESTRATION'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-52FC381077B14D5A";
        conceptKind = "succession";
        relationshipKind = "flow_error";
    }
    succession 'REL-52FC381077B14D5A' first 'validate-requirements-candidate' then 'reject-requirements-delta';

    @EngineeringRelationship {
        sourceId = "REL-532E71B5F81D0808";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-532E71B5F81D0808' from 'export-threat-model' to 'FU-THREAT-EXPORTER';

    @EngineeringRelationship {
        sourceId = "REL-533FBA1058B9E95C";
        conceptKind = "succession";
        relationshipKind = "flow_next";
    }
    succession 'REL-533FBA1058B9E95C' first 'check-acceptance' then 'record-acceptance';

    @EngineeringRelationship {
        sourceId = "REL-541A4C3467E8E83F";
        conceptKind = "succession";
        relationshipKind = "flow_next";
    }
    succession 'REL-541A4C3467E8E83F' first 'resolve-composition' then 'project-process';

    @EngineeringRelationship {
        sourceId = "REL-55210F3A44A05C37";
        conceptKind = "transfer";
        relationshipKind = "flow_transfer";
    }
    part def 'REL-55210F3A44A05C37-context' {
        part 'ACT-IMPLEMENTATION-ENGINEER' : EngineeringPart { port pOut : EngineeringPort; }
        part 'FU-CODE-HEALTH' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-55210F3A44A05C37' from 'ACT-IMPLEMENTATION-ENGINEER'.pOut to 'FU-CODE-HEALTH'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-55A11120E221CC32";
        conceptKind = "transfer";
        relationshipKind = "step_transfer";
    }
    part def 'REL-55A11120E221CC32-context' {
        part 'ACT-GO-CONSUMER' : EngineeringPart { port pOut : EngineeringPort; }
        part 'FU-ALLOCATION-TRACE' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-55A11120E221CC32' from 'ACT-GO-CONSUMER'.pOut to 'FU-ALLOCATION-TRACE'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-55FCE3068F28156D";
        conceptKind = "verification";
        relationshipKind = "verifies";
    }
    verification 'REL-55FCE3068F28156D' : EngineeringVerification {
        subject 'VER-STRICT-MCP-INPUT-SCHEMA' : EngineeringItem;
        objective 'CTRL-STRICT-MCP-INPUT-SCHEMA' : EngineeringRequirement;
    }

    @EngineeringRelationship {
        sourceId = "REL-569D6E48C776B15F";
        conceptKind = "transfer";
        relationshipKind = "step_transfer";
    }
    part def 'REL-569D6E48C776B15F-context' {
        part 'FU-CLI-ORCHESTRATION' : EngineeringPart { port pOut : EngineeringPort; }
        part 'FU-SYSTEM-COMPOSITION' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-569D6E48C776B15F' from 'FU-CLI-ORCHESTRATION'.pOut to 'FU-SYSTEM-COMPOSITION'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-56D94B0E429D076D";
        conceptKind = "verification";
        relationshipKind = "verifies";
    }
    verification 'REL-56D94B0E429D076D' : EngineeringVerification {
        subject 'VER-GIT-REF-VALIDATION' : EngineeringItem;
        objective 'CTRL-GIT-REF-VALIDATION' : EngineeringRequirement;
    }

    @EngineeringRelationship {
        sourceId = "REL-5798E86F25BE11B0";
        conceptKind = "transfer";
        relationshipKind = "step_transfer";
    }
    part def 'REL-5798E86F25BE11B0-context' {
        part 'FU-CLI-ORCHESTRATION' : EngineeringPart { port pOut : EngineeringPort; }
        part 'REF-NAF-V4-1-SPECIFICATION' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-5798E86F25BE11B0' from 'FU-CLI-ORCHESTRATION'.pOut to 'REF-NAF-V4-1-SPECIFICATION'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-58C483036497E0AA";
        conceptKind = "transfer";
        relationshipKind = "step_transfer";
    }
    part def 'REL-58C483036497E0AA-context' {
        part 'FU-CLI-ORCHESTRATION' : EngineeringPart { port pOut : EngineeringPort; }
        part 'REF-LOBSTER-TOOLCHAIN' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-58C483036497E0AA' from 'FU-CLI-ORCHESTRATION'.pOut to 'REF-LOBSTER-TOOLCHAIN'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-5A5165690C6C09E7";
        conceptKind = "succession";
        relationshipKind = "flow_next";
    }
    succession 'REL-5A5165690C6C09E7' first 'check-arguments' then 'answer-tool-call';

    @EngineeringRelationship {
        sourceId = "REL-5AA1BFBF2B743DFF";
        conceptKind = "transfer";
        relationshipKind = "step_transfer";
    }
    part def 'REL-5AA1BFBF2B743DFF-context' {
        part 'ACT-GO-CONSUMER' : EngineeringPart { port pOut : EngineeringPort; }
        part 'FU-MODEL-LOADER' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-5AA1BFBF2B743DFF' from 'ACT-GO-CONSUMER'.pOut to 'FU-MODEL-LOADER'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-5AB925CA4BCA07AA";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-5AB925CA4BCA07AA' from 'publish-artifacts' to 'FU-ASCIIDOC-GENERATOR';

    @EngineeringRelationship {
        sourceId = "REL-5BC7DB8B7D4B6554";
        conceptKind = "transfer";
        relationshipKind = "step_transfer";
    }
    part def 'REL-5BC7DB8B7D4B6554-context' {
        part 'FU-CLI-ORCHESTRATION' : EngineeringPart { port pOut : EngineeringPort; }
        part 'REF-SYSML-V2-TOOLCHAIN' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-5BC7DB8B7D4B6554' from 'FU-CLI-ORCHESTRATION'.pOut to 'REF-SYSML-V2-TOOLCHAIN'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-5C9C6EE212E4FD1D";
        conceptKind = "engineering_extension";
        relationshipKind = "mitigated_by";
    }
    dependency 'REL-5C9C6EE212E4FD1D' from 'AV-TRACEABILITY-GAP-DRIFT' to 'CTRL-TRACEABILITY-COVERAGE';

    @EngineeringRelationship {
        sourceId = "REL-5CDA342C5A721510";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-5CDA342C5A721510' from 'generate-quint' to 'FU-QUINT-EXPORTER';

    @EngineeringRelationship {
        sourceId = "REL-5FACB84907792A6D";
        conceptKind = "succession";
        relationshipKind = "flow_error";
    }
    succession 'REL-5FACB84907792A6D' first 'resolve-composition' then 'report-compose-error';

    @EngineeringRelationship {
        sourceId = "REL-6088122D54F9887C";
        conceptKind = "dependency";
        relationshipKind = "targets";
    }
    dependency 'REL-6088122D54F9887C' from 'AV-PATH-TRAVERSAL-IN-MCP' to 'FU-MCP-SERVER';

    @EngineeringRelationship {
        sourceId = "REL-60F5930F093071BB";
        conceptKind = "transfer";
        relationshipKind = "flow_transfer";
    }
    part def 'REL-60F5930F093071BB-context' {
        part 'ACT-IMPLEMENTATION-ENGINEER' : EngineeringPart { port pOut : EngineeringPort; }
        part 'FU-ELECTRONICS-CHECKS' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-60F5930F093071BB' from 'ACT-IMPLEMENTATION-ENGINEER'.pOut to 'FU-ELECTRONICS-CHECKS'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-6266E1D7DEA7407C";
        conceptKind = "transfer";
        relationshipKind = "step_transfer";
    }
    part def 'REL-6266E1D7DEA7407C-context' {
        part 'ACT-GO-CONSUMER' : EngineeringPart { port pOut : EngineeringPort; }
        part 'FU-MODEL-LOADER' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-6266E1D7DEA7407C' from 'ACT-GO-CONSUMER'.pOut to 'FU-MODEL-LOADER'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-634546C0F4B7F3E2";
        conceptKind = "transfer";
        relationshipKind = "step_transfer";
    }
    part def 'REL-634546C0F4B7F3E2-context' {
        part 'FU-CLI-ORCHESTRATION' : EngineeringPart { port pOut : EngineeringPort; }
        part 'REF-STRUCTURIZR-VALIDATOR' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-634546C0F4B7F3E2' from 'FU-CLI-ORCHESTRATION'.pOut to 'REF-STRUCTURIZR-VALIDATOR'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-63548E120F521F86";
        conceptKind = "dependency";
        relationshipKind = "depends_on";
    }
    dependency 'REL-63548E120F521F86' from 'FU-STRUCTURIZR-EXPORTER' to 'IF-STRUCTURIZR-VALIDATOR-CLI';

    @EngineeringRelationship {
        sourceId = "REL-6397B7893EDBF37A";
        conceptKind = "dependency";
        relationshipKind = "depends_on";
    }
    dependency 'REL-6397B7893EDBF37A' from 'FU-CODE-HEALTH' to 'IF-GO-PKG-VALIDATE';

    @EngineeringRelationship {
        sourceId = "REL-65A619BB6D50001B";
        conceptKind = "transfer";
        relationshipKind = "flow_transfer";
    }
    part def 'REL-65A619BB6D50001B-context' {
        part 'ACT-AI-AGENT' : EngineeringPart { port pOut : EngineeringPort; }
        part 'FU-MCP-SERVER' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-65A619BB6D50001B' from 'ACT-AI-AGENT'.pOut to 'FU-MCP-SERVER'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-6767D40D828449DC";
        conceptKind = "transfer";
        relationshipKind = "step_transfer";
    }
    part def 'REL-6767D40D828449DC-context' {
        part 'ACT-GO-CONSUMER' : EngineeringPart { port pOut : EngineeringPort; }
        part 'FU-VALIDATION-ENGINE' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-6767D40D828449DC' from 'ACT-GO-CONSUMER'.pOut to 'FU-VALIDATION-ENGINE'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-67DABE324CA82BF6";
        conceptKind = "transfer";
        relationshipKind = "reads";
    }
    part def 'REL-67DABE324CA82BF6-context' {
        part 'FU-MODEL-LOADER' : EngineeringPart { port pOut : EngineeringPort; }
        part 'DO-ARCHITECTURE-MODEL' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-67DABE324CA82BF6' from 'FU-MODEL-LOADER'.pOut to 'DO-ARCHITECTURE-MODEL'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-68040CE5FF37711F";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-68040CE5FF37711F' from 'generate-artifacts' to 'FU-CLI-ORCHESTRATION';

    @EngineeringRelationship {
        sourceId = "REL-6956A8549C45D312";
        conceptKind = "transfer";
        relationshipKind = "step_transfer";
    }
    part def 'REL-6956A8549C45D312-context' {
        part 'ACT-GO-CONSUMER' : EngineeringPart { port pOut : EngineeringPort; }
        part 'FU-MODEL-LOADER' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-6956A8549C45D312' from 'ACT-GO-CONSUMER'.pOut to 'FU-MODEL-LOADER'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-69700BF9D662FF2B";
        conceptKind = "transfer";
        relationshipKind = "flow_transfer";
    }
    part def 'REL-69700BF9D662FF2B-context' {
        part 'ACT-IMPLEMENTATION-ENGINEER' : EngineeringPart { port pOut : EngineeringPort; }
        part 'FU-CLI-ORCHESTRATION' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-69700BF9D662FF2B' from 'ACT-IMPLEMENTATION-ENGINEER'.pOut to 'FU-CLI-ORCHESTRATION'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-6A3EAD185E8D8B8D";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-6A3EAD185E8D8B8D' from 'export-structurizr' to 'FU-STRUCTURIZR-EXPORTER';

    @EngineeringRelationship {
        sourceId = "REL-6A98364424CCC18B";
        conceptKind = "transfer";
        relationshipKind = "step_transfer";
    }
    part def 'REL-6A98364424CCC18B-context' {
        part 'ACT-GO-CONSUMER' : EngineeringPart { port pOut : EngineeringPort; }
        part 'FU-MODEL-LOADER' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-6A98364424CCC18B' from 'ACT-GO-CONSUMER'.pOut to 'FU-MODEL-LOADER'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-6B44126B09C3466E";
        conceptKind = "dependency";
        relationshipKind = "depends_on";
    }
    dependency 'REL-6B44126B09C3466E' from 'FU-CLI-ORCHESTRATION' to 'IF-ENGFLOW-CHECK-WRAPPER-CLI';

    @EngineeringRelationship {
        sourceId = "REL-6BB08983CB2D26BE";
        conceptKind = "transfer";
        relationshipKind = "step_transfer";
    }
    part def 'REL-6BB08983CB2D26BE-context' {
        part 'ACT-IMPLEMENTATION-ENGINEER' : EngineeringPart { port pOut : EngineeringPort; }
        part 'FU-GEMARA-EXPORTER' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-6BB08983CB2D26BE' from 'ACT-IMPLEMENTATION-ENGINEER'.pOut to 'FU-GEMARA-EXPORTER'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-6DC3124981EB6EC3";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-6DC3124981EB6EC3' from 'read-link-users' to 'FU-SYSTEM-COMPOSITION';

    @EngineeringRelationship {
        sourceId = "REL-6E52C465675EF906";
        conceptKind = "verification";
        relationshipKind = "verifies";
    }
    verification 'REL-6E52C465675EF906' : EngineeringVerification {
        subject 'VER-NO-PUBLIC-REGISTRY-DEFAULT' : EngineeringItem;
        objective 'CTRL-NO-PUBLIC-REGISTRY-DEFAULT' : EngineeringRequirement;
    }

    @EngineeringRelationship {
        sourceId = "REL-6E736D47074A3CEA";
        conceptKind = "engineering_extension";
        relationshipKind = "bounded_by";
    }
    dependency 'REL-6E736D47074A3CEA' from 'FU-TRLC-EXPORTER' to 'TB-EXTERNAL-VALIDATION-TOOLS';

    @EngineeringRelationship {
        sourceId = "REL-6FB8A1A277A4226F";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-6FB8A1A277A4226F' from 'answer-tool-call' to 'FU-MCP-SERVER';

    @EngineeringRelationship {
        sourceId = "REL-70E825830E52EB2D";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-70E825830E52EB2D' from 'validate-structurizr-dsl' to 'REF-STRUCTURIZR-VALIDATOR';

    @EngineeringRelationship {
        sourceId = "REL-70F91974FAD54ECD";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-70F91974FAD54ECD' from 'render-spec-delta' to 'FU-MODEL-CHANGE';

    @EngineeringRelationship {
        sourceId = "REL-713E0CF28CD1FFDE";
        conceptKind = "transfer";
        relationshipKind = "writes";
    }
    part def 'REL-713E0CF28CD1FFDE-context' {
        part 'FU-VALIDATION-ENGINE' : EngineeringPart { port pOut : EngineeringPort; }
        part 'DO-MODEL-DIAGNOSTICS' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-713E0CF28CD1FFDE' from 'FU-VALIDATION-ENGINE'.pOut to 'DO-MODEL-DIAGNOSTICS'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-738E6C1177C2768B";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-738E6C1177C2768B' from 'list-code-declarations' to 'FU-CODEMAP-INFERENCE';

    @EngineeringRelationship {
        sourceId = "REL-74C68004929C2138";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-74C68004929C2138' from 'report-module-fetch-failed' to 'FU-SYSTEM-COMPOSITION';

    @EngineeringRelationship {
        sourceId = "REL-75A662BE19BB539C";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-75A662BE19BB539C' from 'use-validate-package' to 'FU-VALIDATION-ENGINE';

    @EngineeringRelationship {
        sourceId = "REL-77D1488B438E408E";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-77D1488B438E408E' from 'run-check-wrapper' to 'REF-ENGFLOW-CHECK-WRAPPER';

    @EngineeringRelationship {
        sourceId = "REL-78A21C08F16E3679";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-78A21C08F16E3679' from 'export-process' to 'FU-PROCESS-EXPORTER';

    @EngineeringRelationship {
        sourceId = "REL-7AA33DA291EB7A90";
        conceptKind = "succession";
        relationshipKind = "flow_error";
    }
    succession 'REL-7AA33DA291EB7A90' first 'check-acceptance' then 'refuse-acceptance';

    @EngineeringRelationship {
        sourceId = "REL-7AF891A900D06ED9";
        conceptKind = "succession";
        relationshipKind = "flow_error";
    }
    succession 'REL-7AF891A900D06ED9' first 'replay-flow' then 'report-read-error';

    @EngineeringRelationship {
        sourceId = "REL-7B08FBE9D1D21732";
        conceptKind = "transfer";
        relationshipKind = "flow_transfer";
    }
    part def 'REL-7B08FBE9D1D21732-context' {
        part 'FU-CLI-ORCHESTRATION' : EngineeringPart { port pOut : EngineeringPort; }
        part 'FU-MODEL-LOADER' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-7B08FBE9D1D21732' from 'FU-CLI-ORCHESTRATION'.pOut to 'FU-MODEL-LOADER'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-7BBF8236DF9DBC62";
        conceptKind = "dependency";
        relationshipKind = "interacts_with";
    }
    dependency 'REL-7BBF8236DF9DBC62' from 'ACT-AI-AGENT' to 'IF-CLI-ENGMCP';

    @EngineeringRelationship {
        sourceId = "REL-7CF609209E449D9B";
        conceptKind = "transfer";
        relationshipKind = "writes";
    }
    part def 'REL-7CF609209E449D9B-context' {
        part 'FU-THREAT-EXPORTER' : EngineeringPart { port pOut : EngineeringPort; }
        part 'DO-THREAT-DRAGON-JSON' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-7CF609209E449D9B' from 'FU-THREAT-EXPORTER'.pOut to 'DO-THREAT-DRAGON-JSON'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-7D44D94B6EF6762F";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-7D44D94B6EF6762F' from 'change-requirements' to 'FU-MODEL-CHANGE';

    @EngineeringRelationship {
        sourceId = "REL-7E42BC15F9A9B753";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-7E42BC15F9A9B753' from 'validate-requirements-candidate' to 'FU-VALIDATION-ENGINE';

    @EngineeringRelationship {
        sourceId = "REL-7E90D37FDE60B6B3";
        conceptKind = "transfer";
        relationshipKind = "step_transfer";
    }
    part def 'REL-7E90D37FDE60B6B3-context' {
        part 'ACT-GO-CONSUMER' : EngineeringPart { port pOut : EngineeringPort; }
        part 'FU-MODEL-LOADER' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-7E90D37FDE60B6B3' from 'ACT-GO-CONSUMER'.pOut to 'FU-MODEL-LOADER'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-7F2ACBFC5DD96F41";
        conceptKind = "dependency";
        relationshipKind = "depends_on";
    }
    dependency 'REL-7F2ACBFC5DD96F41' from 'FU-CLI-ORCHESTRATION' to 'IF-GO-PKG-VALIDATE';

    @EngineeringRelationship {
        sourceId = "REL-7F4FF33B8F2A48D4";
        conceptKind = "transfer";
        relationshipKind = "step_transfer";
    }
    part def 'REL-7F4FF33B8F2A48D4-context' {
        part 'ACT-IMPLEMENTATION-ENGINEER' : EngineeringPart { port pOut : EngineeringPort; }
        part 'FU-OSCAL-EXPORTER' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-7F4FF33B8F2A48D4' from 'ACT-IMPLEMENTATION-ENGINEER'.pOut to 'FU-OSCAL-EXPORTER'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-7FC6ACA34A1D4B0B";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-7FC6ACA34A1D4B0B' from 'load-revision-bundle' to 'FU-MODEL-LOADER';

    @EngineeringRelationship {
        sourceId = "REL-804292F70AB37E87";
        conceptKind = "transfer";
        relationshipKind = "writes";
    }
    part def 'REL-804292F70AB37E87-context' {
        part 'FU-STRUCTURIZR-EXPORTER' : EngineeringPart { port pOut : EngineeringPort; }
        part 'DO-STRUCTURIZR-DSL' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-804292F70AB37E87' from 'FU-STRUCTURIZR-EXPORTER'.pOut to 'DO-STRUCTURIZR-DSL'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-8191215394AB99FE";
        conceptKind = "dependency";
        relationshipKind = "depends_on";
    }
    dependency 'REL-8191215394AB99FE' from 'FU-CODE-HEALTH' to 'IF-GO-PKG-MODEL';

    @EngineeringRelationship {
        sourceId = "REL-820C914F7AC0A052";
        conceptKind = "transfer";
        relationshipKind = "flow_transfer";
    }
    part def 'REL-820C914F7AC0A052-context' {
        part 'ACT-GO-CONSUMER' : EngineeringPart { port pOut : EngineeringPort; }
        part 'FU-MODEL-LOADER' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-820C914F7AC0A052' from 'ACT-GO-CONSUMER'.pOut to 'FU-MODEL-LOADER'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-82A111E1D914A0F9";
        conceptKind = "transfer";
        relationshipKind = "flow_transfer";
    }
    part def 'REL-82A111E1D914A0F9-context' {
        part 'ACT-IMPLEMENTATION-ENGINEER' : EngineeringPart { port pOut : EngineeringPort; }
        part 'FU-CLI-ORCHESTRATION' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-82A111E1D914A0F9' from 'ACT-IMPLEMENTATION-ENGINEER'.pOut to 'FU-CLI-ORCHESTRATION'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-854260436BB1F2AD";
        conceptKind = "transfer";
        relationshipKind = "step_transfer";
    }
    part def 'REL-854260436BB1F2AD-context' {
        part 'ACT-GO-CONSUMER' : EngineeringPart { port pOut : EngineeringPort; }
        part 'FU-MODEL-LOADER' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-854260436BB1F2AD' from 'ACT-GO-CONSUMER'.pOut to 'FU-MODEL-LOADER'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-856D81FC0978FCFE";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-856D81FC0978FCFE' from 'resolve-composition' to 'FU-SYSTEM-COMPOSITION';

    @EngineeringRelationship {
        sourceId = "REL-85CEE36056EB8CFE";
        conceptKind = "verification";
        relationshipKind = "verifies";
    }
    verification 'REL-85CEE36056EB8CFE' : EngineeringVerification {
        subject 'VER-MCP-PATH-BOUNDARY' : EngineeringItem;
        objective 'CTRL-MCP-PATH-BOUNDARY' : EngineeringRequirement;
    }

    @EngineeringRelationship {
        sourceId = "REL-85EF5D66A73D662E";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-85EF5D66A73D662E' from 'evaluate-bumped-links' to 'FU-ALLOCATION-TRACE';

    @EngineeringRelationship {
        sourceId = "REL-87B33A684571DE03";
        conceptKind = "transfer";
        relationshipKind = "step_transfer";
    }
    part def 'REL-87B33A684571DE03-context' {
        part 'FU-CLI-ORCHESTRATION' : EngineeringPart { port pOut : EngineeringPort; }
        part 'REF-THREAT-DRAGON-SCHEMAS' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-87B33A684571DE03' from 'FU-CLI-ORCHESTRATION'.pOut to 'REF-THREAT-DRAGON-SCHEMAS'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-87FACDBCF0AE0B59";
        conceptKind = "transfer";
        relationshipKind = "step_transfer";
    }
    part def 'REL-87FACDBCF0AE0B59-context' {
        part 'ACT-IMPLEMENTATION-ENGINEER' : EngineeringPart { port pOut : EngineeringPort; }
        part 'FU-TRLC-EXPORTER' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-87FACDBCF0AE0B59' from 'ACT-IMPLEMENTATION-ENGINEER'.pOut to 'FU-TRLC-EXPORTER'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-8850299FE3706D1B";
        conceptKind = "succession";
        relationshipKind = "flow_error";
    }
    succession 'REL-8850299FE3706D1B' first 'fetch-model-module' then 'report-module-fetch-failed';

    @EngineeringRelationship {
        sourceId = "REL-897E676167BD1BFC";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-897E676167BD1BFC' from 'run-go-toolchain' to 'REF-GO-TOOLCHAIN';

    @EngineeringRelationship {
        sourceId = "REL-8AAA646D9D1CF563";
        conceptKind = "succession";
        relationshipKind = "flow_error";
    }
    succession 'REL-8AAA646D9D1CF563' first 'repin-unchanged-links' then 'restore-bump-files';

    @EngineeringRelationship {
        sourceId = "REL-8AAE559505304059";
        conceptKind = "transfer";
        relationshipKind = "step_transfer";
    }
    part def 'REL-8AAE559505304059-context' {
        part 'ACT-IMPLEMENTATION-ENGINEER' : EngineeringPart { port pOut : EngineeringPort; }
        part 'FU-THREAT-EXPORTER' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-8AAE559505304059' from 'ACT-IMPLEMENTATION-ENGINEER'.pOut to 'FU-THREAT-EXPORTER'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-8AB7D2169599E20D";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-8AB7D2169599E20D' from 'report-lookup-error' to 'ACT-GO-CONSUMER';

    @EngineeringRelationship {
        sourceId = "REL-8BB29CF5893C4459";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-8BB29CF5893C4459' from 'read-contract-items' to 'FU-ALLOCATION-TRACE';

    @EngineeringRelationship {
        sourceId = "REL-8C8513BC76126981";
        conceptKind = "transfer";
        relationshipKind = "flow_transfer";
    }
    part def 'REL-8C8513BC76126981-context' {
        part 'ACT-IMPLEMENTATION-ENGINEER' : EngineeringPart { port pOut : EngineeringPort; }
        part 'FU-ELECTRONICS-CHECKS' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-8C8513BC76126981' from 'ACT-IMPLEMENTATION-ENGINEER'.pOut to 'FU-ELECTRONICS-CHECKS'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-8DBF533D769DA3FA";
        conceptKind = "verification";
        relationshipKind = "verifies";
    }
    verification 'REL-8DBF533D769DA3FA' : EngineeringVerification {
        subject 'VER-TRACE-LINK-INTEGRITY' : EngineeringItem;
        objective 'CTRL-TRACE-LINK-INTEGRITY' : EngineeringRequirement;
    }

    @EngineeringRelationship {
        sourceId = "REL-8F1D0CB2372B14FE";
        conceptKind = "dependency";
        relationshipKind = "depends_on";
    }
    dependency 'REL-8F1D0CB2372B14FE' from 'FU-TRLC-EXPORTER' to 'IF-TRLC-CLI';

    @EngineeringRelationship {
        sourceId = "REL-8F3FA3AC53ADA030";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-8F3FA3AC53ADA030' from 'build-entity-index' to 'FU-MODEL-LOADER';

    @EngineeringRelationship {
        sourceId = "REL-8F5B9168F505B35E";
        conceptKind = "succession";
        relationshipKind = "flow_next";
    }
    succession 'REL-8F5B9168F505B35E' first 'load-bundle' then 'validate-bundle';

    @EngineeringRelationship {
        sourceId = "REL-9047A63BDC5C12E3";
        conceptKind = "transfer";
        relationshipKind = "step_transfer";
    }
    part def 'REL-9047A63BDC5C12E3-context' {
        part 'FU-CLI-ORCHESTRATION' : EngineeringPart { port pOut : EngineeringPort; }
        part 'REF-ENGFLOW-CHECK-WRAPPER' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-9047A63BDC5C12E3' from 'FU-CLI-ORCHESTRATION'.pOut to 'REF-ENGFLOW-CHECK-WRAPPER'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-905319B6B6D5292E";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-905319B6B6D5292E' from 'record-kani' to 'FU-CODEMAP-INFERENCE';

    @EngineeringRelationship {
        sourceId = "REL-9077B99D34261DD7";
        conceptKind = "transfer";
        relationshipKind = "step_transfer";
    }
    part def 'REL-9077B99D34261DD7-context' {
        part 'ACT-IMPLEMENTATION-ENGINEER' : EngineeringPart { port pOut : EngineeringPort; }
        part 'FU-MODEL-CHANGE' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-9077B99D34261DD7' from 'ACT-IMPLEMENTATION-ENGINEER'.pOut to 'FU-MODEL-CHANGE'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-90BB8B99F802EF26";
        conceptKind = "succession";
        relationshipKind = "flow_next";
    }
    succession 'REL-90BB8B99F802EF26' first 'build-trace-matrix' then 'read-catalog-usage';

    @EngineeringRelationship {
        sourceId = "REL-91335AEB5E1C9FD0";
        conceptKind = "verification";
        relationshipKind = "verifies";
    }
    verification 'REL-91335AEB5E1C9FD0' : EngineeringVerification {
        subject 'VER-ARTIFACT-FRESHNESS-GATE' : EngineeringItem;
        objective 'CTRL-ARTIFACT-FRESHNESS-GATE' : EngineeringRequirement;
    }

    @EngineeringRelationship {
        sourceId = "REL-920398A2D7C83CDF";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-920398A2D7C83CDF' from 'run-sysml-toolchain' to 'REF-SYSML-V2-TOOLCHAIN';

    @EngineeringRelationship {
        sourceId = "REL-922DA5C0DAAED471";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-922DA5C0DAAED471' from 'build-revision-index' to 'FU-MODEL-LOADER';

    @EngineeringRelationship {
        sourceId = "REL-9324F12C9D8897B5";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-9324F12C9D8897B5' from 'check-arguments' to 'FU-MCP-SERVER';

    @EngineeringRelationship {
        sourceId = "REL-94C863DC9C8E6F36";
        conceptKind = "transfer";
        relationshipKind = "flow_transfer";
    }
    part def 'REL-94C863DC9C8E6F36-context' {
        part 'ACT-IMPLEMENTATION-ENGINEER' : EngineeringPart { port pOut : EngineeringPort; }
        part 'FU-CLI-ORCHESTRATION' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-94C863DC9C8E6F36' from 'ACT-IMPLEMENTATION-ENGINEER'.pOut to 'FU-CLI-ORCHESTRATION'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-963A91E39B44808C";
        conceptKind = "transfer";
        relationshipKind = "step_transfer";
    }
    part def 'REL-963A91E39B44808C-context' {
        part 'ACT-GO-CONSUMER' : EngineeringPart { port pOut : EngineeringPort; }
        part 'FU-VALIDATION-ENGINE' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-963A91E39B44808C' from 'ACT-GO-CONSUMER'.pOut to 'FU-VALIDATION-ENGINE'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-9697284A30CD5C9D";
        conceptKind = "transfer";
        relationshipKind = "step_transfer";
    }
    part def 'REL-9697284A30CD5C9D-context' {
        part 'ACT-IMPLEMENTATION-ENGINEER' : EngineeringPart { port pOut : EngineeringPort; }
        part 'FU-SYSML-EXPORTER' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-9697284A30CD5C9D' from 'ACT-IMPLEMENTATION-ENGINEER'.pOut to 'FU-SYSML-EXPORTER'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-96AC4B4024486D41";
        conceptKind = "transfer";
        relationshipKind = "step_transfer";
    }
    part def 'REL-96AC4B4024486D41-context' {
        part 'ACT-IMPLEMENTATION-ENGINEER' : EngineeringPart { port pOut : EngineeringPort; }
        part 'FU-STRUCTURIZR-EXPORTER' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-96AC4B4024486D41' from 'ACT-IMPLEMENTATION-ENGINEER'.pOut to 'FU-STRUCTURIZR-EXPORTER'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-96DDBB628BF50A2D";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-96DDBB628BF50A2D' from 'stage-workspace' to 'FU-SYSTEM-COMPOSITION';

    @EngineeringRelationship {
        sourceId = "REL-99640AD91A774667";
        conceptKind = "dependency";
        relationshipKind = "targets";
    }
    dependency 'REL-99640AD91A774667' from 'AV-SCHEMA-SUPPLY-CHAIN-TAMPER' to 'REF-OPEN-OTM-SCHEMA';

    @EngineeringRelationship {
        sourceId = "REL-9990B49C18C60222";
        conceptKind = "succession";
        relationshipKind = "flow_next";
    }
    succession 'REL-9990B49C18C60222' first 'read-catalog-usage' then 'read-unit-placements';

    @EngineeringRelationship {
        sourceId = "REL-9C5C86A2F8E38C86";
        conceptKind = "succession";
        relationshipKind = "flow_next";
    }
    succession 'REL-9C5C86A2F8E38C86' first 'load-revision-bundle' then 'build-revision-index';

    @EngineeringRelationship {
        sourceId = "REL-9C6D0D0EED80D75E";
        conceptKind = "transfer";
        relationshipKind = "flow_transfer";
    }
    part def 'REL-9C6D0D0EED80D75E-context' {
        part 'ACT-IMPLEMENTATION-ENGINEER' : EngineeringPart { port pOut : EngineeringPort; }
        part 'FU-MODEL-CHANGE' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-9C6D0D0EED80D75E' from 'ACT-IMPLEMENTATION-ENGINEER'.pOut to 'FU-MODEL-CHANGE'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-9CD349998835F2C0";
        conceptKind = "succession";
        relationshipKind = "flow_error";
    }
    succession 'REL-9CD349998835F2C0' first 'build-entity-index' then 'report-read-error';

    @EngineeringRelationship {
        sourceId = "REL-9D94DC74E173ED32";
        conceptKind = "dependency";
        relationshipKind = "depends_on";
    }
    dependency 'REL-9D94DC74E173ED32' from 'FU-MCP-SERVER' to 'IF-GO-PKG-MODEL';

    @EngineeringRelationship {
        sourceId = "REL-9F5AB27C35C483CA";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-9F5AB27C35C483CA' from 'scan-source-files' to 'FU-CODE-HEALTH';

    @EngineeringRelationship {
        sourceId = "REL-9F9D0BFE4684AB66";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-9F9D0BFE4684AB66' from 'repin-unchanged-links' to 'FU-CLI-ORCHESTRATION';

    @EngineeringRelationship {
        sourceId = "REL-9FDCC2E669977EAB";
        conceptKind = "dependency";
        relationshipKind = "depends_on";
    }
    dependency 'REL-9FDCC2E669977EAB' from 'FU-QUINT-EXPORTER' to 'IF-GO-PKG-VALIDATE';

    @EngineeringRelationship {
        sourceId = "REL-A11FA4E75029CB7E";
        conceptKind = "transfer";
        relationshipKind = "step_transfer";
    }
    part def 'REL-A11FA4E75029CB7E-context' {
        part 'ACT-IMPLEMENTATION-ENGINEER' : EngineeringPart { port pOut : EngineeringPort; }
        part 'FU-CODEMAP-INFERENCE' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-A11FA4E75029CB7E' from 'ACT-IMPLEMENTATION-ENGINEER'.pOut to 'FU-CODEMAP-INFERENCE'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-A156C2B53E7268A6";
        conceptKind = "succession";
        relationshipKind = "flow_next";
    }
    succession 'REL-A156C2B53E7268A6' first 'read-electronics-sources' then 'write-electronics-outputs';

    @EngineeringRelationship {
        sourceId = "REL-A1D6C65D0413236F";
        conceptKind = "succession";
        relationshipKind = "flow_next";
    }
    succession 'REL-A1D6C65D0413236F' first 'project-composition' then 'read-contract-items';

    @EngineeringRelationship {
        sourceId = "REL-A37383B5AD1D4C19";
        conceptKind = "allocation";
        relationshipKind = "deployed_to";
    }
    part def 'REL-A37383B5AD1D4C19-context' {
        part 'FU-MCP-SERVER' : EngineeringPart;
        part 'DEP-LOCAL-WORKSPACE' : EngineeringPart;
        allocation 'REL-A37383B5AD1D4C19' allocate 'FU-MCP-SERVER' to 'DEP-LOCAL-WORKSPACE';
    }

    @EngineeringRelationship {
        sourceId = "REL-A3E2C2D0AF9F72E2";
        conceptKind = "transfer";
        relationshipKind = "flow_transfer";
    }
    part def 'REL-A3E2C2D0AF9F72E2-context' {
        part 'ACT-IMPLEMENTATION-ENGINEER' : EngineeringPart { port pOut : EngineeringPort; }
        part 'FU-VALIDATION-ENGINE' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-A3E2C2D0AF9F72E2' from 'ACT-IMPLEMENTATION-ENGINEER'.pOut to 'FU-VALIDATION-ENGINE'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-A5F08BB76981DB0A";
        conceptKind = "verification";
        relationshipKind = "verifies";
    }
    verification 'REL-A5F08BB76981DB0A' : EngineeringVerification {
        subject 'VER-ACCEPTANCE-RECORD-CHECK' : EngineeringItem;
        objective 'CTRL-ACCEPTANCE-RECORD-CHECK' : EngineeringRequirement;
    }

    @EngineeringRelationship {
        sourceId = "REL-A6BE9BBEB4A2E9CD";
        conceptKind = "dependency";
        relationshipKind = "targets";
    }
    dependency 'REL-A6BE9BBEB4A2E9CD' from 'AV-TRACEABILITY-GAP-DRIFT' to 'FU-CODEMAP-INFERENCE';

    @EngineeringRelationship {
        sourceId = "REL-A75632CE26B6E82D";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-A75632CE26B6E82D' from 'validate-open-otm-json' to 'REF-OPEN-OTM-SCHEMA';

    @EngineeringRelationship {
        sourceId = "REL-A9950AEF3A8475F5";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-A9950AEF3A8475F5' from 'export-naf' to 'FU-NAF-EXPORTER';

    @EngineeringRelationship {
        sourceId = "REL-A9A59951D996EDE9";
        conceptKind = "verification";
        relationshipKind = "verifies";
    }
    verification 'REL-A9A59951D996EDE9' : EngineeringVerification {
        subject 'VER-GO-WORK-INPUT-VALIDATION' : EngineeringItem;
        objective 'CTRL-GO-WORK-INPUT-VALIDATION' : EngineeringRequirement;
    }

    @EngineeringRelationship {
        sourceId = "REL-AA8248FE3ADE9920";
        conceptKind = "transfer";
        relationshipKind = "step_transfer";
    }
    part def 'REL-AA8248FE3ADE9920-context' {
        part 'ACT-GO-CONSUMER' : EngineeringPart { port pOut : EngineeringPort; }
        part 'FU-CODEMAP-INFERENCE' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-AA8248FE3ADE9920' from 'ACT-GO-CONSUMER'.pOut to 'FU-CODEMAP-INFERENCE'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-AAA0FE787977FCB7";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-AAA0FE787977FCB7' from 'read-unit-placements' to 'FU-MODEL-LOADER';

    @EngineeringRelationship {
        sourceId = "REL-AAD03EA37A7B64B4";
        conceptKind = "succession";
        relationshipKind = "flow_next";
    }
    succession 'REL-AAD03EA37A7B64B4' first 'load-model-documents' then 'check-model';

    @EngineeringRelationship {
        sourceId = "REL-AC00E9E54AAFA629";
        conceptKind = "transfer";
        relationshipKind = "step_transfer";
    }
    part def 'REL-AC00E9E54AAFA629-context' {
        part 'ACT-AI-AGENT' : EngineeringPart { port pOut : EngineeringPort; }
        part 'FU-MCP-SERVER' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-AC00E9E54AAFA629' from 'ACT-AI-AGENT'.pOut to 'FU-MCP-SERVER'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-ADF6383D960E165F";
        conceptKind = "succession";
        relationshipKind = "flow_error";
    }
    succession 'REL-ADF6383D960E165F' first 'check-arguments' then 'reject-tool-call';

    @EngineeringRelationship {
        sourceId = "REL-AE954CD892426D4C";
        conceptKind = "dependency";
        relationshipKind = "depends_on";
    }
    dependency 'REL-AE954CD892426D4C' from 'FU-LOBSTER-EXPORTER' to 'IF-LOBSTER-CLI';

    @EngineeringRelationship {
        sourceId = "REL-AF3CD7EE3815A978";
        conceptKind = "dependency";
        relationshipKind = "interacts_with";
    }
    dependency 'REL-AF3CD7EE3815A978' from 'ACT-GO-CONSUMER' to 'IF-GO-MODEL-LOADING';

    @EngineeringRelationship {
        sourceId = "REL-B0B7B4867073E4C4";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-B0B7B4867073E4C4' from 'sync-workspace' to 'FU-CLI-ORCHESTRATION';

    @EngineeringRelationship {
        sourceId = "REL-B11D3E9513DA103C";
        conceptKind = "transfer";
        relationshipKind = "step_transfer";
    }
    part def 'REL-B11D3E9513DA103C-context' {
        part 'FU-CLI-ORCHESTRATION' : EngineeringPart { port pOut : EngineeringPort; }
        part 'REF-GO-TOOLCHAIN' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-B11D3E9513DA103C' from 'FU-CLI-ORCHESTRATION'.pOut to 'REF-GO-TOOLCHAIN'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-B16372E0B582D851";
        conceptKind = "dependency";
        relationshipKind = "depends_on";
    }
    dependency 'REL-B16372E0B582D851' from 'FU-THREAT-EXPORTER' to 'IF-THREAT-DRAGON-SCHEMA';

    @EngineeringRelationship {
        sourceId = "REL-B2CC49678F3F7718";
        conceptKind = "dependency";
        relationshipKind = "targets";
    }
    dependency 'REL-B2CC49678F3F7718' from 'AV-SCHEMA-SUPPLY-CHAIN-TAMPER' to 'REF-THREAT-DRAGON-SCHEMAS';

    @EngineeringRelationship {
        sourceId = "REL-B2EFDF38C57C2F73";
        conceptKind = "dependency";
        relationshipKind = "depends_on";
    }
    dependency 'REL-B2EFDF38C57C2F73' from 'FU-MODEL-CHANGE' to 'IF-GO-PKG-MODEL';

    @EngineeringRelationship {
        sourceId = "REL-B3891C1C3E8D43C6";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-B3891C1C3E8D43C6' from 'reject-tool-call' to 'ACT-AI-AGENT';

    @EngineeringRelationship {
        sourceId = "REL-B494764EAB82A9A6";
        conceptKind = "transfer";
        relationshipKind = "step_transfer";
    }
    part def 'REL-B494764EAB82A9A6-context' {
        part 'FU-CLI-ORCHESTRATION' : EngineeringPart { port pOut : EngineeringPort; }
        part 'REF-TRLC-TOOLCHAIN' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-B494764EAB82A9A6' from 'FU-CLI-ORCHESTRATION'.pOut to 'REF-TRLC-TOOLCHAIN'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-B5AC617E2209835F";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-B5AC617E2209835F' from 'edit-model' to 'ACT-IMPLEMENTATION-ENGINEER';

    @EngineeringRelationship {
        sourceId = "REL-B83795AEC231AF42";
        conceptKind = "succession";
        relationshipKind = "flow_next";
    }
    succession 'REL-B83795AEC231AF42' first 'load-requirements-delta' then 'merge-requirements-candidate';

    @EngineeringRelationship {
        sourceId = "REL-BBA33199A4C8CFB7";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-BBA33199A4C8CFB7' from 'follow-naf-specification' to 'REF-NAF-V4-1-SPECIFICATION';

    @EngineeringRelationship {
        sourceId = "REL-BCC37ED62AFC61C9";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-BCC37ED62AFC61C9' from 'report-load-error' to 'ACT-IMPLEMENTATION-ENGINEER';

    @EngineeringRelationship {
        sourceId = "REL-BDC19F87FD2E2059";
        conceptKind = "transfer";
        relationshipKind = "step_transfer";
    }
    part def 'REL-BDC19F87FD2E2059-context' {
        part 'FU-CLI-ORCHESTRATION' : EngineeringPart { port pOut : EngineeringPort; }
        part 'FU-VIEW-PROJECTION' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-BDC19F87FD2E2059' from 'FU-CLI-ORCHESTRATION'.pOut to 'FU-VIEW-PROJECTION'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-BDF284DD6BA15598";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-BDF284DD6BA15598' from 'receive-tool-call' to 'FU-MCP-SERVER';

    @EngineeringRelationship {
        sourceId = "REL-BDFCE1037DF5E841";
        conceptKind = "engineering_extension";
        relationshipKind = "mitigated_by";
    }
    dependency 'REL-BDFCE1037DF5E841' from 'AV-PATH-TRAVERSAL-IN-MCP' to 'CTRL-MCP-PATH-BOUNDARY';

    @EngineeringRelationship {
        sourceId = "REL-BE1A0668BDFA5864";
        conceptKind = "dependency";
        relationshipKind = "depends_on";
    }
    dependency 'REL-BE1A0668BDFA5864' from 'FU-CODE-HEALTH' to 'IF-GO-PKG-CODEMAP';

    @EngineeringRelationship {
        sourceId = "REL-BE85E2DD5CCC7ACC";
        conceptKind = "transfer";
        relationshipKind = "writes";
    }
    part def 'REL-BE85E2DD5CCC7ACC-context' {
        part 'FU-MODEL-LOADER' : EngineeringPart { port pOut : EngineeringPort; }
        part 'DO-MODEL-BUNDLE' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-BE85E2DD5CCC7ACC' from 'FU-MODEL-LOADER'.pOut to 'DO-MODEL-BUNDLE'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-BEFDBFFB53DAE33C";
        conceptKind = "transfer";
        relationshipKind = "writes";
    }
    part def 'REL-BEFDBFFB53DAE33C-context' {
        part 'FU-SYSTEM-COMPOSITION' : EngineeringPart { port pOut : EngineeringPort; }
        part 'DO-COMPOSITION-RESULT' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-BEFDBFFB53DAE33C' from 'FU-SYSTEM-COMPOSITION'.pOut to 'DO-COMPOSITION-RESULT'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-C03B4C6D659C65D8";
        conceptKind = "transfer";
        relationshipKind = "step_transfer";
    }
    part def 'REL-C03B4C6D659C65D8-context' {
        part 'ACT-GO-CONSUMER' : EngineeringPart { port pOut : EngineeringPort; }
        part 'FU-SYSTEM-COMPOSITION' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-C03B4C6D659C65D8' from 'ACT-GO-CONSUMER'.pOut to 'FU-SYSTEM-COMPOSITION'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-C0CF33F1533EABD9";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-C0CF33F1533EABD9' from 'validate-bundle' to 'FU-VALIDATION-ENGINE';

    @EngineeringRelationship {
        sourceId = "REL-C139691071B5EBB7";
        conceptKind = "verification";
        relationshipKind = "verifies";
    }
    verification 'REL-C139691071B5EBB7' : EngineeringVerification {
        subject 'VER-TRACEABILITY-COVERAGE' : EngineeringItem;
        objective 'CTRL-TRACEABILITY-COVERAGE' : EngineeringRequirement;
    }

    @EngineeringRelationship {
        sourceId = "REL-C14D1E0A5A7D260D";
        conceptKind = "engineering_extension";
        relationshipKind = "bounded_by";
    }
    dependency 'REL-C14D1E0A5A7D260D' from 'FU-THREAT-EXPORTER' to 'TB-EXTERNAL-VALIDATION-TOOLS';

    @EngineeringRelationship {
        sourceId = "REL-C48A8A24A12E264C";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-C48A8A24A12E264C' from 'write-trace-matrix' to 'FU-ALLOCATION-TRACE';

    @EngineeringRelationship {
        sourceId = "REL-C5462A84B5B762E0";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-C5462A84B5B762E0' from 'restore-bump-files' to 'FU-CLI-ORCHESTRATION';

    @EngineeringRelationship {
        sourceId = "REL-C5498672EF1DE974";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-C5498672EF1DE974' from 'fetch-model-module' to 'REF-CUE-OCI-MODULE-REGISTRY';

    @EngineeringRelationship {
        sourceId = "REL-C5AC35827043841F";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-C5AC35827043841F' from 'use-asciidoc-package' to 'FU-ASCIIDOC-GENERATOR';

    @EngineeringRelationship {
        sourceId = "REL-C62A85D540883BE3";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-C62A85D540883BE3' from 'project-composition' to 'FU-SYSTEM-COMPOSITION';

    @EngineeringRelationship {
        sourceId = "REL-C636B2A21252BAC9";
        conceptKind = "dependency";
        relationshipKind = "depends_on";
    }
    dependency 'REL-C636B2A21252BAC9' from 'FU-MCP-SERVER' to 'IF-GO-PKG-VALIDATE';

    @EngineeringRelationship {
        sourceId = "REL-C65835E800D67BB5";
        conceptKind = "succession";
        relationshipKind = "flow_error";
    }
    succession 'REL-C65835E800D67BB5' first 'diff-models' then 'report-compare-error';

    @EngineeringRelationship {
        sourceId = "REL-C6ED2BB9761294BD";
        conceptKind = "transfer";
        relationshipKind = "step_transfer";
    }
    part def 'REL-C6ED2BB9761294BD-context' {
        part 'ACT-GO-CONSUMER' : EngineeringPart { port pOut : EngineeringPort; }
        part 'FU-CODEMAP-INFERENCE' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-C6ED2BB9761294BD' from 'ACT-GO-CONSUMER'.pOut to 'FU-CODEMAP-INFERENCE'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-C8097D73FB3EBA31";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-C8097D73FB3EBA31' from 'validate-examples' to 'FU-CLI-ORCHESTRATION';

    @EngineeringRelationship {
        sourceId = "REL-C8874D6A54D3D0F7";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-C8874D6A54D3D0F7' from 'check-model' to 'FU-VALIDATION-ENGINE';

    @EngineeringRelationship {
        sourceId = "REL-CBB97983472F3FF7";
        conceptKind = "guard";
        relationshipKind = "guarded_by";
    }
    state 'REL-CBB97983472F3FF7-context' : EngineeringState {
        action 'STATE-MODEL-VALID' : EngineeringAction;
        action 'CTRL-STRICT-MCP-INPUT-SCHEMA' : EngineeringAction;
        transition 'REL-CBB97983472F3FF7' first 'STATE-MODEL-VALID' if true then 'CTRL-STRICT-MCP-INPUT-SCHEMA';
    }

    @EngineeringRelationship {
        sourceId = "REL-CC26ADB229638ACA";
        conceptKind = "engineering_extension";
        relationshipKind = "bounded_by";
    }
    dependency 'REL-CC26ADB229638ACA' from 'FU-STRUCTURIZR-EXPORTER' to 'TB-EXTERNAL-VALIDATION-TOOLS';

    @EngineeringRelationship {
        sourceId = "REL-CD3ACF2E912142F1";
        conceptKind = "transfer";
        relationshipKind = "step_transfer";
    }
    part def 'REL-CD3ACF2E912142F1-context' {
        part 'ACT-GO-CONSUMER' : EngineeringPart { port pOut : EngineeringPort; }
        part 'FU-MODEL-LOADER' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-CD3ACF2E912142F1' from 'ACT-GO-CONSUMER'.pOut to 'FU-MODEL-LOADER'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-CDECA2ECF33FC75F";
        conceptKind = "succession";
        relationshipKind = "flow_next";
    }
    succession 'REL-CDECA2ECF33FC75F' first 'evaluate-links' then 'read-link-users';

    @EngineeringRelationship {
        sourceId = "REL-CDF33573A9ECBCE7";
        conceptKind = "succession";
        relationshipKind = "flow_next";
    }
    succession 'REL-CDF33573A9ECBCE7' first 'evaluate-bumped-links' then 'repin-unchanged-links';

    @EngineeringRelationship {
        sourceId = "REL-CE24A4335AEBEDD2";
        conceptKind = "transfer";
        relationshipKind = "writes";
    }
    part def 'REL-CE24A4335AEBEDD2-context' {
        part 'FU-MCP-SERVER' : EngineeringPart { port pOut : EngineeringPort; }
        part 'DO-MCP-TOOL-RESULT' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-CE24A4335AEBEDD2' from 'FU-MCP-SERVER'.pOut to 'DO-MCP-TOOL-RESULT'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-CE8DE4F1FA36CA71";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-CE8DE4F1FA36CA71' from 'validate-threat-dragon-json' to 'REF-THREAT-DRAGON-SCHEMAS';

    @EngineeringRelationship {
        sourceId = "REL-CF490754BA1ECD75";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-CF490754BA1ECD75' from 'export-oscal' to 'FU-OSCAL-EXPORTER';

    @EngineeringRelationship {
        sourceId = "REL-D0DE829788463528";
        conceptKind = "succession";
        relationshipKind = "flow_error";
    }
    succession 'REL-D0DE829788463528' first 'read-unit-placements' then 'report-read-error';

    @EngineeringRelationship {
        sourceId = "REL-D21B98C53E84EF0B";
        conceptKind = "transfer";
        relationshipKind = "step_transfer";
    }
    part def 'REL-D21B98C53E84EF0B-context' {
        part 'FU-SYSTEM-COMPOSITION' : EngineeringPart { port pOut : EngineeringPort; }
        part 'REF-CUE-OCI-MODULE-REGISTRY' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-D21B98C53E84EF0B' from 'FU-SYSTEM-COMPOSITION'.pOut to 'REF-CUE-OCI-MODULE-REGISTRY'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-D275B775291609BD";
        conceptKind = "transfer";
        relationshipKind = "step_transfer";
    }
    part def 'REL-D275B775291609BD-context' {
        part 'FU-CLI-ORCHESTRATION' : EngineeringPart { port pOut : EngineeringPort; }
        part 'FU-VALIDATION-ENGINE' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-D275B775291609BD' from 'FU-CLI-ORCHESTRATION'.pOut to 'FU-VALIDATION-ENGINE'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-D2DF2108EF6F792E";
        conceptKind = "transfer";
        relationshipKind = "writes";
    }
    part def 'REL-D2DF2108EF6F792E-context' {
        part 'FU-MODEL-LOADER' : EngineeringPart { port pOut : EngineeringPort; }
        part 'DO-CANONICAL-SEMANTIC-MODEL' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-D2DF2108EF6F792E' from 'FU-MODEL-LOADER'.pOut to 'DO-CANONICAL-SEMANTIC-MODEL'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-D4C17022C0A374CC";
        conceptKind = "transfer";
        relationshipKind = "step_transfer";
    }
    part def 'REL-D4C17022C0A374CC-context' {
        part 'ACT-GO-CONSUMER' : EngineeringPart { port pOut : EngineeringPort; }
        part 'FU-ALLOCATION-TRACE' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-D4C17022C0A374CC' from 'ACT-GO-CONSUMER'.pOut to 'FU-ALLOCATION-TRACE'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-D55F6D5C9FA6F5C2";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-D55F6D5C9FA6F5C2' from 'export-lobster' to 'FU-LOBSTER-EXPORTER';

    @EngineeringRelationship {
        sourceId = "REL-D6630064D6DB8AB4";
        conceptKind = "succession";
        relationshipKind = "flow_error";
    }
    succession 'REL-D6630064D6DB8AB4' first 'load-revision-bundle' then 'report-compare-error';

    @EngineeringRelationship {
        sourceId = "REL-D7BE133C49C26EBF";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-D7BE133C49C26EBF' from 'report-compose-error' to 'ACT-GO-CONSUMER';

    @EngineeringRelationship {
        sourceId = "REL-D9322F70BF03059A";
        conceptKind = "transfer";
        relationshipKind = "step_transfer";
    }
    part def 'REL-D9322F70BF03059A-context' {
        part 'ACT-IMPLEMENTATION-ENGINEER' : EngineeringPart { port pOut : EngineeringPort; }
        part 'FU-ALLOCATION-TRACE' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-D9322F70BF03059A' from 'ACT-IMPLEMENTATION-ENGINEER'.pOut to 'FU-ALLOCATION-TRACE'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-DA53286A42297199";
        conceptKind = "transfer";
        relationshipKind = "writes";
    }
    part def 'REL-DA53286A42297199-context' {
        part 'FU-MODEL-CHANGE' : EngineeringPart { port pOut : EngineeringPort; }
        part 'DO-REQUIREMENTS-DOCUMENT' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-DA53286A42297199' from 'FU-MODEL-CHANGE'.pOut to 'DO-REQUIREMENTS-DOCUMENT'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-DC6460FC5BE9218B";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-DC6460FC5BE9218B' from 'report-compare-error' to 'ACT-GO-CONSUMER';

    @EngineeringRelationship {
        sourceId = "REL-DF94F9A8117C885D";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-DF94F9A8117C885D' from 'check-changed-files' to 'FU-CODE-HEALTH';

    @EngineeringRelationship {
        sourceId = "REL-E2206AEE7E2B4601";
        conceptKind = "transfer";
        relationshipKind = "writes";
    }
    part def 'REL-E2206AEE7E2B4601-context' {
        part 'FU-ALLOCATION-TRACE' : EngineeringPart { port pOut : EngineeringPort; }
        part 'DO-REQUIREMENT-LINK-STATUS' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-E2206AEE7E2B4601' from 'FU-ALLOCATION-TRACE'.pOut to 'DO-REQUIREMENT-LINK-STATUS'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-E6134BEEFB9A3A7B";
        conceptKind = "succession";
        relationshipKind = "flow_next";
    }
    succession 'REL-E6134BEEFB9A3A7B' first 'merge-requirements-candidate' then 'validate-requirements-candidate';

    @EngineeringRelationship {
        sourceId = "REL-E75B93B894A74F66";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-E75B93B894A74F66' from 'show-links' to 'FU-ALLOCATION-TRACE';

    @EngineeringRelationship {
        sourceId = "REL-EC073BE26257DD9C";
        conceptKind = "dependency";
        relationshipKind = "targets";
    }
    dependency 'REL-EC073BE26257DD9C' from 'AV-MALFORMED-MODEL-INPUT' to 'FU-MODEL-LOADER';

    @EngineeringRelationship {
        sourceId = "REL-EC535616F6927588";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-EC535616F6927588' from 'reject-requirements-delta' to 'FU-MODEL-CHANGE';

    @EngineeringRelationship {
        sourceId = "REL-ED38A9C71C3191C1";
        conceptKind = "succession";
        relationshipKind = "flow_next";
    }
    succession 'REL-ED38A9C71C3191C1' first 'read-kicad-design' then 'report-electronics-findings';

    @EngineeringRelationship {
        sourceId = "REL-ED50DCDD2CDDA4CC";
        conceptKind = "succession";
        relationshipKind = "flow_next";
    }
    succession 'REL-ED50DCDD2CDDA4CC' first 'resolve-composition' then 'project-composition';

    @EngineeringRelationship {
        sourceId = "REL-EEB2310398E1F6F2";
        conceptKind = "dependency";
        relationshipKind = "depends_on";
    }
    dependency 'REL-EEB2310398E1F6F2' from 'FU-THREAT-EXPORTER' to 'IF-OPEN-OTM-SCHEMA';

    @EngineeringRelationship {
        sourceId = "REL-F07739924C16D681";
        conceptKind = "transfer";
        relationshipKind = "step_transfer";
    }
    part def 'REL-F07739924C16D681-context' {
        part 'ACT-IMPLEMENTATION-ENGINEER' : EngineeringPart { port pOut : EngineeringPort; }
        part 'FU-CODE-HEALTH' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-F07739924C16D681' from 'ACT-IMPLEMENTATION-ENGINEER'.pOut to 'FU-CODE-HEALTH'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-F0949ABAE71087CA";
        conceptKind = "transfer";
        relationshipKind = "flow_transfer";
    }
    part def 'REL-F0949ABAE71087CA-context' {
        part 'ACT-GO-CONSUMER' : EngineeringPart { port pOut : EngineeringPort; }
        part 'FU-CODEMAP-INFERENCE' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-F0949ABAE71087CA' from 'ACT-GO-CONSUMER'.pOut to 'FU-CODEMAP-INFERENCE'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-F0B53FC843714C96";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-F0B53FC843714C96' from 'replace-requirements' to 'FU-MODEL-CHANGE';

    @EngineeringRelationship {
        sourceId = "REL-F1CF1EDC0DE83F95";
        conceptKind = "dependency";
        relationshipKind = "depends_on";
    }
    dependency 'REL-F1CF1EDC0DE83F95' from 'FU-CLI-ORCHESTRATION' to 'IF-GO-PKG-ASCIIDOC';

    @EngineeringRelationship {
        sourceId = "REL-F2CDDDE95F7FA7A4";
        conceptKind = "succession";
        relationshipKind = "flow_error";
    }
    succession 'REL-F2CDDDE95F7FA7A4' first 'read-catalog-usage' then 'report-read-error';

    @EngineeringRelationship {
        sourceId = "REL-F65E45C55B502A3B";
        conceptKind = "transfer";
        relationshipKind = "step_transfer";
    }
    part def 'REL-F65E45C55B502A3B-context' {
        part 'FU-CLI-ORCHESTRATION' : EngineeringPart { port pOut : EngineeringPort; }
        part 'FU-CODEMAP-INFERENCE' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-F65E45C55B502A3B' from 'FU-CLI-ORCHESTRATION'.pOut to 'FU-CODEMAP-INFERENCE'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-F6755F20C9C373AD";
        conceptKind = "transfer";
        relationshipKind = "flow_transfer";
    }
    part def 'REL-F6755F20C9C373AD-context' {
        part 'ACT-GO-CONSUMER' : EngineeringPart { port pOut : EngineeringPort; }
        part 'FU-MODEL-LOADER' : EngineeringPart { port pIn : EngineeringPort; }
        flow 'REL-F6755F20C9C373AD' from 'ACT-GO-CONSUMER'.pOut to 'FU-MODEL-LOADER'.pIn;
    }

    @EngineeringRelationship {
        sourceId = "REL-F72B93D004A28E74";
        conceptKind = "dependency";
        relationshipKind = "depends_on";
    }
    dependency 'REL-F72B93D004A28E74' from 'FU-NAF-EXPORTER' to 'IF-NAF-V4-1-SPECIFICATION';

    @EngineeringRelationship {
        sourceId = "REL-F808BADA7946F75D";
        conceptKind = "succession";
        relationshipKind = "flow_error";
    }
    succession 'REL-F808BADA7946F75D' first 'validate-model' then 'fail-validation';

    @EngineeringRelationship {
        sourceId = "REL-F9F6AF303201AF41";
        conceptKind = "dependency";
        relationshipKind = "depends_on";
    }
    dependency 'REL-F9F6AF303201AF41' from 'FU-CLI-ORCHESTRATION' to 'IF-GO-PKG-COMPOSITION';

    @EngineeringRelationship {
        sourceId = "REL-FB6988A6DDD6C7A0";
        conceptKind = "engineering_extension";
        relationshipKind = "bounded_by";
    }
    dependency 'REL-FB6988A6DDD6C7A0' from 'FU-SYSML-EXPORTER' to 'TB-EXTERNAL-VALIDATION-TOOLS';

    @EngineeringRelationship {
        sourceId = "REL-FD48660AB2790FD5";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-FD48660AB2790FD5' from 'write-electronics-outputs' to 'FU-ELECTRONICS-CHECKS';

    @EngineeringRelationship {
        sourceId = "REL-FDD9CBB42412115B";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-FDD9CBB42412115B' from 'report-electronics-findings' to 'FU-ELECTRONICS-CHECKS';

    @EngineeringRelationship {
        sourceId = "REL-FE0645A36FB72976";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-FE0645A36FB72976' from 'merge-requirements-candidate' to 'FU-MODEL-CHANGE';

    @EngineeringRelationship {
        sourceId = "REL-FEA11A0D9DA02EC2";
        conceptKind = "succession";
        relationshipKind = "flow_next";
    }
    succession 'REL-FEA11A0D9DA02EC2' first 'build-entity-index' then 'build-trace-matrix';

    @EngineeringRelationship {
        sourceId = "REL-FED819FB04FEBEB3";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-FED819FB04FEBEB3' from 'read-kicad-design' to 'FU-ELECTRONICS-CHECKS';

    @EngineeringRelationship {
        sourceId = "REL-FF1F7D29C3448C73";
        conceptKind = "succession";
        relationshipKind = "flow_error";
    }
    succession 'REL-FF1F7D29C3448C73' first 'build-trace-matrix' then 'report-read-error';

    @EngineeringRelationship {
        sourceId = "REL-FFE6760421FF8D31";
        conceptKind = "dependency";
        relationshipKind = "flow_ref";
    }
    dependency 'REL-FFE6760421FF8D31' from 'validate-model' to 'FU-VALIDATION-ENGINE';
}
