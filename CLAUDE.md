# notiflex-platform

## 프로젝트 개요

Notiflex — B2B 알림 SaaS 플랫폼. 「AI 시대에 개발자가 알아야 할 인프라 구성 배포 with 클로드 코드」 실습 저장소.

## 기술 스택

- **언어**: Go 표준 라이브러리 (외부 프레임워크 없음)
- **컨테이너**: scratch 베이스 이미지

## GCP 설정

- **프로젝트 ID**: `my-gitaiops-project-516517`
- **리전**: `asia-northeast3` (서울)
- **존**: `asia-northeast3-a`

## Artifact Registry

```
asia-northeast3-docker.pkg.dev/my-gitaiops-project-516517/notiflex
```

## 행동 규칙

- 변경 전 현재 상태를 먼저 확인한다.
- 클러스터·저장소에 영향을 주는 작업은 항상 확인 후 실행한다.
