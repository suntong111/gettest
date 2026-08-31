# Case Scope

## meta
- case_id: webmims-onvif-device-status
- created: 2026-08-31T16:19:23.0976874+08:00
- operator: local
- project_root: D:\Go\workspace\gin
- primary_skill: go-rust-reverse/SKILL.md
- primary_id: R33
- lead_role: lead
- specialist_roles: []
- hint: 分析原版webMims Go二进制的ONVIF设备信息与在线状态逻辑
- preset: offline-sample

## auth
- status: granted
- basis: own_system
- evidence_of_auth: preset:offline-sample (owner-operated local file)
- MUST NOT proceed if status != granted

## in_scope
- assets:
  - D:\Go\workspace\gin\work\ai-interface-audit-20260831\evidence\archives\webmims\payload\webMims_server\bin\webMims_main
- surfaces: []
- activities: []

## out_of_scope
- assets: []
- activities: [dos, phishing_real_users, unrestricted_exfil]

## network_profile
- mode: offline
- notes: |
    offline | lab_only | authorized_target_only | unrestricted_lab
    Change mode only after auth.status = granted.

## deliverables
- report: true
- field_journal: true
- diagrams: true
- timeline: true

## constraints
- timebox: {}
- stealth: low
- data_handling: anonymize

## signoff
- ready_for_act: true
- checklist:
  - [x] auth.status = granted
  - [x] in_scope.assets non-empty OR offline sample path set
  - [x] network_profile.mode chosen
  - [ ] out_of_scope reviewed
  - [ ] roles assigned (see skills/ops/role-map.md)

## ops_refs
- skills/ops/scope-contract.md
- skills/ops/evidence-finding-path.md
- skills/ops/role-map.md
- skills/ops/timeline-workitem.md
- skills/ops/IDENTITY.md