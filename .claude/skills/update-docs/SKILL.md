---
name: update-docs
description: Sync this repo's documentation files (JOURNEY.md, README*.md, CLAUDE.md, docs/**/*.md, claude-context/**/*.md, and any other tracked markdown doc that exists now or gets added later) to match the work actually completed, then commit the result. Use at the end of a book chapter (장), when the user invokes /update-docs, or when they ask to "문서 갱신", "문서 동기화", "JOURNEY.md 업데이트" or similar. Discovers doc files dynamically every run — never assume a fixed file list, since new chapters introduce new docs.
---

# /update-docs

Notiflex 실습 저장소는 매 장(챕터)이 끝날 때 `JOURNEY.md`를 비롯한 문서들이 실제로 한 작업을 반영해야 한다. 이 스킬은 그 동기화 작업을 수행하고 커밋까지 끝낸다.

**핵심 설계 원칙: 문서 목록을 절대 하드코딩하지 않는다.** 이 스킬이 쓰인 시점에는 `JOURNEY.md`, `CLAUDE.md` 정도만 있지만, 이후 장에서 `README.md`, `ONBOARDING.md`, `docs/architecture-decisions.md`, `claude-context/architecture.md` 같은 문서가 다시 생길 수 있다 (과거 이 저장소에 실제로 있었다). 매번 아래처럼 **그 시점의 저장소를 다시 스캔**해서 문서 목록을 구하라. 특정 파일 이름을 전제하고 로직을 짜면 다음 장에서 새 문서가 추가되는 순간 이 스킬은 무용지물이 된다.

## 절차

### 1. 문서 파일 동적 탐지

```bash
git ls-files '*.md'
```

Git에 커밋된 모든 마크다운 파일을 가져온다 (경로 무관 — 루트, `docs/`, `claude-context/`, 새로 생길 디렉터리 전부 포함). `.claude/skills/**/*.md`처럼 이 스킬 자신이나 다른 스킬의 문서는 제외한다 — 레포지토리 문서(독자/운영자를 위한 문서)만 대상이다. 커밋되지 않은 untracked `*.md`가 있다면 `git status`로 같이 파악해 "신규 추가된 문서"로 취급한다.

### 2. 동기화 기준점(diff window) 파악

마지막으로 문서를 갱신(=이 스킬을 실행)한 시점을 찾는다:

```bash
git log -1 --format=%H -- $(git ls-files '*.md')
```

이 스킬의 커밋은 항상 최소 한 개의 문서 파일을 건드리므로, 추적 중인 문서 파일들 중 가장 최근 커밋이 "마지막 동기화 지점"의 좋은 근사치다. 그 커밋 해시를 `BASE`로 두고:

```bash
git log --oneline $BASE..HEAD        # 그 사이의 작업 커밋들
git diff --stat $BASE..HEAD          # 변경된 파일 종류/규모
```

문서 파일이 하나도 없거나(최초 실행) `git log`가 아무것도 못 찾으면, 저장소 전체 히스토리(또는 가장 오래된 커밋)를 기준점으로 삼는다.

### 3. 작업 내용 수집

`$BASE..HEAD` 사이에 실제로 무엇이 바뀌었는지 파악한다 — 코드(`app/`), 인프라 매니페스트(`k8s/`, `argocd/`, `helm-values/` 등), CI 설정, GCP 리소스 변경 등. 이번 대화(현재 세션)에서 사용자와 함께 겪은 트러블슈팅이나 도구 선택도 포함한다 — 이건 git diff만으로는 알 수 없고 대화 맥락에서 가져와야 한다. `CLAUDE.md`에 적힌 GCP 설정(프로젝트 ID, 리전 등)과 실제로 사용한 값이 다르면 그것도 변경 대상이다.

### 4. 문서별 갱신 — 각 문서의 기존 구조를 따른다

각 문서를 **그 문서가 이미 쓰고 있는 형식 그대로** 갱신한다. 새 포맷을 강요하지 말 것.

- **JOURNEY.md**: 이미 표 형식 규칙이 있다.
  - 진행 현황 표: 이번에 끝난 서브챕터의 상태를 `⬜` → `✅`로, 완료일을 오늘 날짜로, 비고에 핵심 결과를 한 줄로 채운다.
  - 현재 버전 / 현재 리소스 표: 이번 작업으로 바뀌거나 새로 생긴 컴포넌트·리소스를 반영한다.
  - 트러블슈팅 이력: 이번 챕터에서 겪은 문제·해결을 "문제 | 해결" 형식으로 추가한다 (없으면 건너뛴다).
  - 도구 선택 기록: 3-프롬프트 패턴(탐색→비교→실행)으로 도구를 고른 일이 있었다면 기록한다 (없으면 건너뛴다).
- **그 외 기존 문서** (`README.md`, `CLAUDE.md`, `ONBOARDING.md`, `docs/*.md`, `claude-context/*.md` 등): 읽어보고 서술된 사실(저장소 구조, 설정값, 명령어, 아키텍처 설명 등)이 현재 상태와 맞는지 확인한다. 안 맞는 부분만 고치고, 맞는 부분은 그대로 둔다. 문서가 통째로 비어있는 섹션(예: 초기 템플릿의 빈 표)을 이번 작업 내용으로 채워도 좋다.
- **신규 문서**: 1단계에서 찾은 새로 추가된(untracked) 문서가 있다면 그 내용이 이번 작업을 제대로 반영하는지 검토하고, 필요하면 다듬는다. (문서를 새로 만드는 것 자체은 이 스킬의 책임이 아니다 — 이미 작성된 신규 문서를 "갱신 대상"에 포함시키는 것만 담당한다.)

문서 내용이 실제로 틀리지 않다면 건드리지 않는다 — 모든 문서를 매번 리라이트하지 말 것.

### 5. 변경 요약 제시 + 사용자 확인

CLAUDE.md의 행동 규칙("변경 전 현재 상태를 먼저 확인한다", "저장소에 영향을 주는 작업은 항상 확인 후 실행한다")에 따라, 커밋 전에 반드시:

```bash
git status
git diff
```

위 결과를 바탕으로 어떤 문서를 왜 고쳤는지 짧게 요약해서 사용자에게 보여주고 커밋 진행 여부를 확인받는다. 사용자가 수정을 요청하면 반영 후 다시 확인받는다.

### 6. 커밋

승인을 받으면 이 저장소의 기존 커밋 스타일을 따라 커밋한다 (예: `docs: ch2 완료 — JOURNEY.md 생성 및 진행 현황 기록`처럼 `docs: ch<N> 완료 — <핵심 요약>` 형태). 변경된 문서 파일만 `git add`하고(`-A`/`.` 금지), 커밋한다. 이 세션에 attribution 푸터 규칙이 있다면 그대로 따른다. `--amend`, `--force`, `--no-verify` 등은 사용하지 않는다.

## 반복 사용에 대한 메모

다음 장에서 이 스킬을 다시 호출하면, 1단계가 그 시점에 존재하는 모든 문서를 다시 스캔하고 2단계가 "이전 /update-docs 커밋"을 자동으로 새 기준점으로 잡기 때문에, 코드를 전혀 바꾸지 않아도 새로 추가된 문서까지 자연스럽게 다뤄진다.
