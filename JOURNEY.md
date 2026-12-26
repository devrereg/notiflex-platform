# Notiflex 여정 기록

이 파일은 독자가 실제로 진행한 내용을 기록한다. AI가 각 챕터 완료 시 자동으로 업데이트한다.

## 진행 현황

| 챕터 | 서브챕터 | 상태 | 완료일 | 비고 |
|------|---------|------|--------|------|
| ch2 | 2.2 설치 확인 | ✅ | 2026-12-03 | gcloud CLI 신규 설치 (Homebrew), kubectl은 기존 설치됨 |
| ch2 | 2.3 gcloud 설정 | ✅ | 2026-12-03 | 프로젝트 my-gitaiops-project-516517, asia-northeast3 |
| ch2 | 2.4 GitHub 저장소 | ✅ | 2026-12-03 | devrereg/notiflex-platform (재실습 리셋: 기존 책 예제 fork 내용을 force-push로 초기화) |
| ch2 | 2.5 GKE 클러스터 | ✅ | 2026-12-03 | notiflex-cluster, e2-medium ×2 Spot, Gateway API 활성화 |
| ch2 | 2.6 빌드/배포 | ✅ | 2026-12-03 | notiflex/api:v0.1.0, replicas 2 |
| ch2 | 2.7 첫 커밋 | ✅ | 2026-12-03 | |
| ch3 | 3.2 GitOps 도구 | ✅ | 2026-12-18 | ArgoCD 선택. 클러스터에 이미 설치된 v3.6.4 재사용(설치 생략), Application `notiflex-api` 등록 (`k8s/smb` 자동 동기화, prune·selfHeal) |
| ch3 | 3.3 기능 추가 | ✅ | 2026-12-19 | `GET /version` 추가 (빌드 시 `-ldflags`로 버전 주입). Cloud Build로 v0.2.0 빌드 → `deployment.yaml` 태그 수정·push → ArgoCD 롤링 업데이트 |
| ch3 | 3.4 CI | ✅ | 2026-12-19 | GitHub Actions `.github/workflows/ci.yaml` 추가. `test`(gofmt·vet·test) → `build`(main push 시 `sha-<커밋7자리>` 태그로 Artifact Registry push, PR은 빌드만). 인증은 Workload Identity Federation(키 파일 없음). 첫 실행 성공 → `api:sha-f1f1ff2` |
| ch3 | 3.5 CI-CD 연결 | ✅ | 2026-12-21 | ci.yaml에 `deploy` 작업 추가: build 성공 후 `k8s/smb/deployment.yaml` 이미지 태그를 `sha-<커밋>`으로 바꿔 `github-actions[bot]`이 main에 push → ArgoCD 자동 동기화. 첫 자동 배포 `sha-7bcd740` 롤아웃, `/version` 응답 확인 |
| ch4 | 4.2 메트릭 모니터링 | ✅ | 2026-12-22 | kube-prometheus-stack 96.9.1을 helm CLI로 `monitoring` 네임스페이스에 설치 (values: `k8s/monitoring/values.yaml`). Alertmanager 끔(4.4에서), 보존 2일·PVC 없음, 작은 노드에 맞춰 requests 축소, GKE 관리 control plane 수집 끔. Grafana port-forward 접속·기본 대시보드 확인, Prometheus Targets 전부 UP, `kube_deployment_status_replicas_available{namespace="notiflex"}` = 2. 앱 `/metrics`는 아직 없음 |
| ch4 | 4.3 로그 수집 | ✅ | 2026-12-23 | Loki 7.7.0(SingleBinary·파일시스템·보존 48h·PVC 없음)와 Fluent Bit 0.59.1(DaemonSet, 노드 2대)을 helm CLI로 `monitoring` 네임스페이스에 설치 (values: `k8s/monitoring/loki-values.yaml`, `fluent-bit-values.yaml`). Grafana에 Loki 데이터소스 추가(`values.yaml`의 `additionalDataSources`). 라벨 `namespace`·`pod`·`container`·`app`, Explore에서 `{namespace="notiflex"}` 조회 확인. 처음엔 Grafana Alloy로 설치했다가 책 기준 Fluent Bit으로 교체. 앱은 시작 로그 한 줄뿐이라 `rollout restart`로 새 로그를 만들어 확인 (요청 로깅은 아직 없음) |
| ch4 | 4.4 알림 | ✅ | 2026-12-25 | kube-prometheus-stack values에서 Alertmanager 활성화(emptyDir·requests 축소) 후 `helm upgrade`. 알림 규칙은 PrometheusRule `notiflex-alerts`(`k8s/smb/prometheusrule.yaml`)로 만들어 ArgoCD가 GitOps로 배포 (`ruleSelector`가 `{}`라 라벨 없이 로드). 규칙 `NotiflexPodRestarted`: `increase(kube_pod_container_status_restarts_total{namespace="notiflex"}[5m]) > 0`, `for: 1m`, severity warning. 10초마다 죽는 busybox `crash-test` 파드로 Pending → Firing → Alertmanager UI 카드 도착 확인. 실제 Slack/Email 채널은 연동하지 않음(차트 기본 `null` receiver, 운영 환경에서 적용) |
| ch5 | 5.2 트래픽 관리 | ⬜ | | |
| ch5 | 5.3 무중단 배포 | ⬜ | | |
| ch6 | 6.1 캐시 | ⬜ | | |
| ch6 | 6.2 시크릿 관리 | ⬜ | | |
| ch6 | 6.3 Canary 전환 | ⬜ | | |
| ch7 | 7.2 멀티 노드풀 | ⬜ | | |
| ch7 | 7.3 App of Apps | ⬜ | | |
| ch7 | 7.4 멀티테넌시 | ⬜ | | |
| ch8 | 8.1 메시징 | ⬜ | | |
| ch8 | 8.2 트레이싱 | ⬜ | | |
| ch8 | 8.3 CronJob | ⬜ | | |
| ch9 | 9.1 저장소 분석 | ⬜ | | |
| ch9 | 9.2 회고 | ⬜ | | |
| ch9 | 9.3 온보딩 문서 | ⬜ | | |
| ch9 | 9.4 GitAIOps 분석 | ⬜ | | |
| ch9 | 9.5 마무리 | ⬜ | | |

## 도구 선택 기록

독자가 3-프롬프트 패턴(탐색→비교→실행)에서 실제로 선택한 도구와 이유를 기록한다.

| 영역 | 선택 | 검토한 대안 | 선택 이유 |
|------|------|-----------|----------|
| GitOps (CD) | ArgoCD | Flux | 웹 UI로 동기화 상태와 리소스 관계를 볼 수 있어 학습에 유리. 7.3 App of Apps, 6.3 Canary(Argo Rollouts)와 이어짐 |
| CI | GitHub Actions | Cloud Build 트리거 | 코드가 GitHub에 있고 PR 화면에서 결과를 바로 확인 가능. 3.5에서 워크플로가 `deployment.yaml` 태그를 갱신·커밋 → ArgoCD 배포로 바로 이어짐 |
| 배포 자동화 (CI→CD 연결) | CI가 매니페스트 태그 갱신·커밋 | ArgoCD Image Updater | 추가 설치 없이 ci.yaml 한 파일에서 흐름이 보이고, 배포 이력이 Git 커밋으로 남아 `git revert`로 롤백 가능 |
| 메트릭 모니터링 | Prometheus + Grafana (kube-prometheus-stack) | GKE 관리형 Prometheus(GMP) + Cloud Monitoring, Datadog, Grafana Cloud, VictoriaMetrics | 책 실습과 같고, 직접 설치하며 exporter·scrape·PromQL 원리를 익히기 좋음. 여기서 배운 개념이 GMP·Grafana Cloud 등에서도 그대로 통함 |
| 로그 수집 | Loki + Fluent Bit | Grafana Alloy(처음 설치했다가 교체), EFK(Elasticsearch+Fluent Bit+Kibana), GKE Cloud Logging(기본 활성화됨) | 책 실습과 같음. Loki는 라벨만 인덱싱해 작은 노드에 맞고, 4.2의 Grafana에서 메트릭과 로그를 함께 조회 가능. Elasticsearch는 메모리 부담이 큼 |
| 알림 | PrometheusRule + Alertmanager | Grafana Alerting | 책 실습과 같음. 규칙이 쿠버네티스 리소스(YAML)라 Git에 두고 ArgoCD로 배포하는 GitOps 흐름에 자연스러움 |
| 모니터링 설치 방식 | helm CLI 직접 설치 | ArgoCD Application으로 Helm 차트 배포 | 책과 1:1로 따라가며 이해하기 위해. values 파일만 Git에 기록하고, ArgoCD로 옮기는 건 7.3 App of Apps에서 다룸 |

## 현재 버전

| 컴포넌트 | 버전 | 변경 이력 |
|---------|------|----------|
| Go | 1.25 | ch2.6에서 처음 설정 (OTel SDK, valkey-go 요구사항 선반영) |
| Notiflex 이미지 | sha-7bcd740 | ch2.6 최초 빌드(v0.1.0) → ch3.3 `/version` 추가(v0.2.0) → ch3.4부터 CI가 `sha-<커밋>` 태그로 자동 빌드 → ch3.5부터 CI가 자동 배포(`sha-7bcd740`) |
| ArgoCD | v3.6.4 | ch3.2 기존 설치분 재사용, Application 등록 |
| Helm (로컬 CLI) | v4.3.3 | ch4.2 설치 (Intel Mac이라 공식 릴리스 바이너리를 `~/.local/bin`에 설치) |
| kube-prometheus-stack | 차트 96.9.1 (Operator v0.96.0, Prometheus v3.17.0, Grafana 13.4.0) | ch4.2 helm 릴리스 `monitoring`으로 설치 → ch4.4 Alertmanager v0.35.1 활성화 |
| Loki | 차트 7.7.0 (Loki 3.6.20) | ch4.3 helm 릴리스 `loki`로 설치 |
| Fluent Bit | 차트 0.59.1 (Fluent Bit 5.2.2) | ch4.3 helm 릴리스 `fluent-bit`으로 설치 (Grafana Alloy 1.17.0을 설치했다가 제거) |
| Kafka | | |
| OTel SDK | | |

## 현재 리소스

| 노드풀 | 머신 타입 | 노드 수 | 주요 워크로드 |
|--------|----------|---------|-------------|
| default-pool | e2-medium (Spot) | 2 | notiflex-api (replicas 2, ArgoCD 관리), ArgoCD, 모니터링(`monitoring` 네임스페이스: Prometheus, Alertmanager, Grafana, Prometheus Operator, kube-state-metrics, node-exporter ×2, Loki, Fluent Bit ×2). 노드 메모리가 빠듯함 (ch4.4 후 `kubectl top nodes` 기준 81% / 67%). CPU requests는 한 노드가 ~90%라 새 Pod는 다른 노드로 배치됨 |

## 트러블슈팅 이력

독자가 겪은 문제와 해결 방법을 기록한다. 같은 문제를 다시 겪지 않도록 한다.

| 챕터 | 문제 | 해결 |
|------|------|------|
| ch2.4 | GitHub에 동일 이름(`notiflex-platform`) 저장소가 이미 존재 (책 저자 저장소를 fork한 상태, 9장까지 완성된 예제 내용 포함) | `gh repo clone`으로 클론 후, 가드레일의 재실습 절차대로 `git rm -rf .` + `git clean -fd` + `git commit --allow-empty` + `git push --force`로 리셋 |
| ch2.5 | GKE 클러스터 생성 시 Kubernetes Engine API, Compute Engine API가 비활성화 상태 | `gcloud services enable container.googleapis.com compute.googleapis.com` 실행 |
| ch2.5 | `kubectl`에 `gke-gcloud-auth-plugin`이 없다는 경고 | `gcloud components install gke-gcloud-auth-plugin` 설치 |
| ch2.6 | `gcloud builds submit` 실행 시 Cloud Build API 비활성화 | `gcloud services enable cloudbuild.googleapis.com` 실행 |
| ch2.6 | API 활성화 후에도 `PERMISSION_DENIED: ... roles/serviceusage.serviceUsageConsumer` 에러 반복 (신규 프로젝트 권한 전파 지연) | 자동 재시도로 해결 (약 2분 소요) |
| ch2.6 | 전파 후에도 Cloud Build가 사용하는 기본 Compute 서비스 계정(`<PROJECT_NUMBER>-compute@developer.gserviceaccount.com`)에 소스 업로드 버킷 접근 권한 없음 (`storage.objects.get` 403) | 해당 서비스 계정에 `roles/storage.objectViewer`, `roles/logging.logWriter`, `roles/artifactregistry.writer` IAM 바인딩 추가 |
| ch4.2 | `brew install helm` 실패 (Intel Mac: Homebrew가 바이너리를 제공하지 않아 소스 빌드로 넘어가다 Command Line Tools 버전 문제로 중단) | get.helm.sh에서 공식 릴리스(`helm-v4.3.3-darwin-amd64.tar.gz`)를 받아 sha256 검증 후 `~/.local/bin/helm`에 설치 |
| ch4.2 | Grafana Pod `OOMKilled` 반복 (대시보드·데이터소스 로더 사이드카 `grafana-sc-*`의 memory limit 96Mi가 기동 시 부족). 본체도 기동 직후 ~245Mi로 limit 256Mi에 근접 | values에서 사이드카 limit 256Mi(requests 64Mi), Grafana 본체 limit 384Mi(requests 192Mi)로 상향 후 `helm upgrade` |
| ch4.2 | `helm uninstall` 후 `prometheus-...-0` Pod만 계속 Running (Prometheus 커스텀 리소스가 finalizer `monitoring.coreos.com/status-cleanup` 때문에 삭제 대기 중인데, 그 finalizer를 떼 줄 Operator가 같이 삭제됨) | `kubectl patch prometheus <이름> -n monitoring --type=merge -p '{"metadata":{"finalizers":null}}'`로 finalizer 제거 → 가비지 컬렉션으로 StatefulSet·Pod 자동 삭제 |
| ch4.3 | Loki Pod `CrashLoopBackOff` (`mkdir /var/loki: read-only file system`). 7.x 차트는 `singleBinary.persistence.enabled: false`이면 `/var/loki`에 아무 볼륨도 붙이지 않고, 루트 파일시스템은 읽기 전용 | `singleBinary.extraVolumes`·`extraVolumeMounts`로 emptyDir을 `/var/loki`에 마운트 후 `helm upgrade` (`helm template`으로는 잡히지 않음) |
| ch4.3 | Alloy 최초 실행 직후 `status=400 ... timestamp too old` 에러 (노드의 기존 로그 파일을 처음부터 읽어 1주일 넘은 줄을 Loki가 거부) | 시작 직후 몇 초만 발생하는 일회성 현상이라 조치 불필요. Fluent Bit은 기본값이 새 줄부터 읽기(`Read_from_Head off`)라 발생하지 않음 |
| ch4.3 | Fluent Bit 기동 시 `invalid 'line_format' value: key` → Loki 출력 초기화 실패 | Loki 출력의 `Line_Format`은 `json` 또는 `key_value`만 가능 → `json`으로 수정 |
| ch4.3 | Loki에 저장된 로그 본문이 원문이 아니라 `{"time":...,"log":...}` JSON으로 감싸짐 (CRI 파서가 남긴 `time` 키 때문에 `Drop_Single_Key raw`가 동작하지 않음) | `Remove_Keys`에 `time` 추가 (타임스탬프는 이미 Loki 항목 시간으로 사용). 원래 JSON으로 찍는 앱의 로그는 JSON으로 남는 게 정상 |
| ch4.4 | 테스트용 장애를 만들려 했으나 앱 이미지가 scratch라 셸이 없어 `kubectl exec`로 프로세스를 죽일 수 없음 | 같은 네임스페이스에 `kubectl run crash-test --image=busybox --restart=Always -- sh -c "sleep 10; exit 1"`로 재시작 반복 파드를 띄워 테스트 (ArgoCD 관리 리소스가 아니라 prune 대상 아님). 확인 후 `kubectl delete pod crash-test -n notiflex` |
