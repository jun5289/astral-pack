# ASTRAL CLASS 서버 — 인수인계 문서

> 마지막 갱신: 2026-11-30. 이 문서는 다른 작업자(사람 또는 AI 봇)가 이어서 작업할 수 있도록 지금까지의 구성, 현재 상태, 남은 과제를 정리한 것입니다.

---

## 1. 한눈에 보기

| 항목 | 값 |
|---|---|
| 게임 | Minecraft Java **1.21.1**, **Fabric Loader 0.20.1** + **Kilt 21.1.19**(NeoForge 모드를 Fabric에서 실행) |
| 서버 주소 | `steambang11.duckdns.org` (기본 포트 25565) |
| 핵심 모드 | **ASTRAL CLASS** (모드 ID `aijobs`, jar 이름 `ai-jobs-<버전>.jar`), 현재 **0.17.10** |
| 배포 저장소 | https://github.com/jun5289/astral-pack (Public, 이 저장소) |
| 플레이어 실행기 다운로드 | https://github.com/jun5289/astral-pack/raw/main/download/ASTRAL-Launcher.zip |
| 서버 버킷 다운로드 | https://github.com/jun5289/astral-pack/raw/main/download/ASTRAL-Server.zip |
| 실행기/도구 소스 | 이 저장소 `tools/astral-launcher/` (Go 1.24) |

전체 구조:

```
[운영자 PC]                           [GitHub: jun5289/astral-pack]           [플레이어 PC]  /  [서버 PC]
CurseForge 인스턴스(SSTEAM 1.9\mods) ─┐
ai-jobs 최신 jar (files/mods)  ───────┼─ astral-packtool.exe ─→ manifest.json ─→ ASTRAL Launcher.exe (클라이언트 모드)
notice.txt / pack.json  ──────────────┘    (Commit → Push)     auto/, files/      astral-server-updater (서버 모드)
                                                               resourcepack/  ──→ 서버 리소스팩(접속 시 자동 적용)
```

---

## 2. 이 저장소의 구성

| 경로 | 설명 | 누가 수정 |
|---|---|---|
| `pack.json` | 팩 설정: 버전, MC/Fabric 버전, 서버 주소, 메모리, CurseForge 인스턴스 경로, 제외/클라이언트 전용 목록 | 운영자 |
| `notice.txt` | 실행기에 표시되는 공지·패치 노트 (UTF-8) | 운영자 |
| `files/mods/` | 직접 올리는 모드 (ASTRAL jar 등). `files/config/`는 플레이어 PC에 **없을 때만** 설치 | 운영자 |
| `auto/mods/` | packtool이 자동 생성. Modrinth에 없는 모드 사본. **직접 수정 금지** | packtool |
| `manifest.json` | 실행기·서버 버킷이 읽는 업데이트 목록 (packtool이 생성) | packtool |
| `astral-packtool.exe` | 목록 생성기 (Windows) | — |
| `resourcepack/ASTRAL-Korean.zip` | 서버 리소스팩(한글 번역 4종 통합본). 원본 4개 zip도 같은 폴더에 보관 | — |
| `download/` | 배포용 zip (실행기, 서버 버킷) | — |
| `tools/astral-launcher/` | 실행기·packtool·서버 업데이터 Go 소스 | 개발자 |

### pack.json 주요 필드
- `packVersion`: 실행기에 표시되는 버전 (현재 `0.17.10`)
- `minecraft`/`fabricLoader`: `1.21.1` / `0.20.1`
- `server.address`: 실행기가 Quick Play(`--quickPlayMultiplayer`)로 자동 접속할 주소
- `javaArgs`: 플레이어 기본 메모리 (`-Xmx6G -Xms2G`). 플레이어가 공식 런처에서 바꾸면 그 값 유지
- `baseUrl`: `https://raw.githubusercontent.com/jun5289/astral-pack/main/files/`
- `managedDirs`: `["mods"]` — 목록에 없는 jar는 `.launcher-backup/<시각>/`으로 이동(삭제 안 함)
- `keepPlayerEdits`: `["config/"]`
- `importMods.from`: `C:\Users\User\curseforge\minecraft\Instances\SSTEAM 1.9\mods` (운영자 PC 경로)
- `importMods.exclude`: `["astral-class-", "ai-jobs-"]` — 인스턴스의 옛 ASTRAL jar는 가져오지 않음. 최신 ASTRAL jar는 `files/mods/`에 직접 둔다
- `importMods.clientOnly`: `["main-menu-credits-", "journeymap-webmap-"]` — Modrinth가 모르는 클라이언트 전용 모드
- `launcher.version`/`downloadUrl`: 실행기 새 버전 알림용

---

## 3. 운영 절차

### 3-1. 업데이트 배포 (모드·공지·설정 변경 시)
1. GitHub Desktop에서 **Fetch → Pull origin** (반드시 먼저. 안 하면 옛 `pack.json`으로 목록이 만들어지거나 Push 충돌)
2. 변경
   - ASTRAL 수정: 새 `ai-jobs-<버전>.jar`(`-sources` 제외)를 `files/mods/`에 넣고 옛 jar 삭제, `pack.json`의 `packVersion` 갱신
   - 다른 모드: CurseForge `SSTEAM 1.9` 인스턴스에서 추가/삭제/업데이트
   - 공지: `notice.txt`
3. `astral-packtool.exe` 더블클릭 → `[완료] ... 파일 N개` 확인
4. **Commit → Push**
5. 플레이어는 실행기 재실행, 서버는 `start.bat` 재시작으로 자동 반영 (GitHub 캐시로 1~5분 지연 가능)

> **주의:** GitHub 웹에서 `notice.txt`만 고치면 실행기에 반영되지 않는다. packtool로 `manifest.json`을 다시 만들어야 한다.

### 3-2. packtool이 하는 일
- `files/` 아래 파일 → GitHub raw URL로 등록
- `importMods.from`의 jar → SHA-1로 Modrinth 조회(`POST /v2/version_files`)
  - 있으면 Modrinth CDN 링크로 등록 (현재 83개)
  - 없으면 `auto/mods/`로 복사 후 GitHub에서 배포 (현재 25개, `ssteam-*` 자작 모드 포함)
- Modrinth 프로젝트의 `server_side == "unsupported"` → `side: "client"` 표시 (서버에 설치 안 함, 현재 33개)
- `manifest.json`에 `sideInfo: true` 기록 (서버 업데이터가 이 값을 요구)

### 3-3. 서버 리소스팩
- `server.properties`:
  ```
  resource-pack=https://raw.githubusercontent.com/jun5289/astral-pack/main/resourcepack/ASTRAL-Korean.zip
  resource-pack-sha1=58fc659391c8d4a0d61981f7801e1a61fe04779d
  require-resource-pack=false
  ```
- 통합본 내용: 16개 모드의 `ko_kr.json`(음식 애드온 13종, relics, morerelics, sodium). 번역 원문은 그대로, 위치만 합침.
- **리소스팩을 고치면 SHA-1이 바뀌므로 `resource-pack-sha1`도 갱신**해야 한다. (packtool 대상 아님)
- 플레이어 PC에서는 `resourcepacks/`가 아니라 `.astralclass/downloads/`에 저장된다.

---

## 4. 프로그램 상세

### 4-1. ASTRAL Launcher (플레이어용, Windows)
- 파일: `ASTRAL Launcher.exe` + `launcher.json`(manifestUrl) + `사용법.txt`
- WebView2 기반 화면 (`github.com/jchv/go-webview2`, 순수 Go, 크로스 컴파일 가능)
- 동작: manifest 다운로드(캐시 회피 `?t=`) → 클라이언트용 파일만 SHA-256 검증 동기화 → Fabric 프로필 JSON을 받아 **전용 버전** `astral-class-1.21.1-fabric-0.20.1` 생성(+ Quick Play 인자) → 공식 런처 `launcher_profiles.json`(및 MS Store판 `launcher_profiles_microsoft_store.json`)에 "ASTRAL CLASS" 프로필 추가(.bak 백업, 다른 프로필 보존, 손상 파일은 수정 안 함) → [게임 시작]이 공식 런처 실행
- 게임 폴더: `%APPDATA%\.astralclass` (기존 .minecraft와 분리)
- 로그: `%LOCALAPPDATA%\AstralLauncher\launcher.log`
- Microsoft 로그인은 공식 런처가 처리 (실행기는 계정 정보를 다루지 않음). 그래서 공식 런처에서 [플레이] 1회 클릭 필요
- 실행 중 공식 런처가 켜져 있으면 프로필 덮어쓰기 방지를 위해 중단하고 안내
- 버전 1.0.0, 코드 서명 없음 → 첫 실행 시 SmartScreen 경고

### 4-2. 서버 버킷 (ASTRAL-Server.zip)
- `start.bat`/`start.sh` → `astral-server-updater(.exe)` 실행 → 서버용 모드만 동기화(`side: client` 제외, 이전에 있던 클라이언트 전용 jar는 백업으로 이동) → `extra-mods/`의 jar를 `mods/`로 복사(유지) → Fabric 서버 런처 `fabric-server-launch.jar` 준비(meta.fabricmc.net, 최신 stable installer) → EULA 미동의 시 콘솔에서 y 확인 → Java 실행
- Java 옵션: Aikar G1GC 플래그, `MEMORY=8G` (start.bat 상단)
- 월드, config, server.properties 등은 절대 건드리지 않음
- 기존 서버에서 옮길 때: world·config·server.properties·ops/whitelist 등만 복사, mods는 복사하지 않음 (자세한 건 zip 안 `서버_사용법.txt`)

### 4-3. 소스 구조 (`tools/astral-launcher/`)
| 경로 | 내용 |
|---|---|
| `internal/patch` | manifest 파싱·검증(경로 탈출/플레이어 데이터 폴더 차단), 동기화(Syncer), Fabric 버전 생성, 런처 프로필, 전체 Update 흐름 |
| `internal/packtool` | pack.json → manifest 생성, CurseForge 인스턴스 가져오기, Modrinth 조회 |
| `internal/server` | 서버 업데이터 (Fabric 서버 jar, extra-mods, EULA) |
| `cmd/launcher` | 실행기 (Windows: `ui_windows.go` + `index.html`, 그 외 OS: 터미널 모드) |
| `cmd/packtool` | packtool 실행 파일 |
| `cmd/serverupdater` | 서버 업데이터 실행 파일 |
| `cmd/verifypack` | 개발용: 저장소의 manifest와 GitHub 호스팅 파일 해시 대조 |

빌드/테스트 (Go 1.24, 리눅스에서 Windows용 크로스 빌드 가능):
```bash
cd tools/astral-launcher
go test ./...
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-H windowsgui -s -w" -o "ASTRAL Launcher.exe" ./cmd/launcher
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o astral-packtool.exe ./cmd/packtool
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o astral-server-updater.exe ./cmd/serverupdater
go run ./cmd/verifypack <astral-pack 경로> https://raw.githubusercontent.com/jun5289/astral-pack/main/
```
- 단위 테스트 16개 (모두 통과 상태로 인계)
- 실행기 기본 설정은 `cmd/launcher/default-config.json`, 배포본은 옆의 `launcher.json`이 덮어씀
- 실행기 새 버전을 낼 때: `internal/patch/run.go`의 `LauncherVersion` 증가 → 빌드 → `download/ASTRAL-Launcher.zip` 교체 → `pack.json`의 `launcher.version` 갱신 → packtool → Push

---

## 5. 현재 상태 (2026-11-30)

### 완료 / 확인됨
- 실행기: Windows에서 화면 표시, 업데이트, 게임 실행까지 운영자가 확인
- ASTRAL 0.17.10: Relics 관련 Mixin 크래시(`RelicsGlitchCopyDisableMixin`이 Kilt 리맵된 `GlitchyIllusionEntity.tick`을 못 찾아 Critical injection failure) 수정 후 배포. 운영자 PC에서 게임 진입 확인
- emerald-economy 0.6.4: 상점·경매장 검색창, 주식 터미널 입력창 한글 입력 지원(자체 위젯 `TerminalInput` → koreanpatch 미적용 문제), 상점 매입가 밸런스 조정 — 운영자가 배포
- manifest: 109개 파일(Modrinth 83 / GitHub 26), 해시 불일치 0, `sideInfo: true`
- 서버 리소스팩 통합본 업로드, `server.properties` 설정 안내

### 미확인 / 진행 중
- 서버 버킷(`start.bat`)으로 실제 서버 구동 — **미확인**
- 서버 리소스팩 수락 창이 뜨지 않는 문제 — `resource-pack-sha1` 미입력 상태였음. sha1 입력 + 서버 재시작 + 클라이언트 서버 목록의 "서버 리소스 팩" 설정 확인 필요
- 0.17.10의 서버 렉 개선 효과 — 실측 안 됨 (spark 프로파일 권장)
- 헤르메스 너프, 아테나 골렘 R키 토글 등 이전 요청의 게임 내 검증 — 미확인

---

## 6. 남은 과제 (우선순위 순)

1. **ASTRAL jar 용량 축소 (중요)**: `ai-jobs-0.17.10.jar`가 약 **101MB**로 GitHub 파일 한도(100MiB)에 근접. 내용의 95%가 텍스처(`assets/aijobs/textures`, PNG 128개 약 95MB, 타로 카드 828×1441 장당 약 3MB)와 한글 폰트 2개(각 약 6MB). 타로 이미지를 절반 크기로 줄이면 2.9MB → 0.6MB(시험 결과). 전체 30MB 안팎 예상. 폰트 서브셋 검토.
2. 서버 버킷으로 서버 이전 및 구동 확인, 서버 리소스팩 적용 확인
3. 렉 측정: 서버 `extra-mods/`에 spark(Fabric 1.21.1) 추가 → `spark profiler start/stop` 결과로 원인 모드 특정
4. 모드 구성 점검 (충돌 의심):
   - `sable-fabric`과 `sable-neoforge` 동시 존재
   - `create-aeronautics-bundled`와 `create-neoforge` 중복 가능성
   - `journeymap-webmap`이 1.21.4용
   - `culturaldelights-0.17.8 (1).jar` 파일명 정리
5. 재배포 라이선스: `auto/mods`의 타인 모드 21개(Kilt, BiomesOPlenty, Create, Sophisticated 등)는 GitHub로 재배포 중. 배포 허용 여부 확인 필요
6. 실행기 개선 후보: 자체 아이콘, 코드 서명, 실행기 자체 자동 업데이트, 차등(부분) 다운로드

---

## 7. 반드시 지킬 것
- **플레이어/서버 데이터 보호**: world, saves, options.txt, servers.dat, 서버 config/server.properties는 어떤 도구도 수정·삭제하지 않는다. 모드 정리도 삭제가 아닌 `.launcher-backup/` 이동.
- **packtool 전에 항상 Pull.**
- **서버와 클라이언트의 ASTRAL jar는 같은 파일**이어야 접속 가능. 버전 번호를 유지한 채 jar만 바꾸면 겉으로 구분되지 않으니 주의.
- 다른 모드(특히 Kilt로 로드되는 NeoForge 모드)를 대상으로 하는 Mixin은 대상이 없을 때 크래시하지 않도록 `require = 0` 또는 조건부 적용.
- 서버 전용 모드는 플레이어 팩(CurseForge 인스턴스)에 넣지 말고 서버 `extra-mods/`에.
- 확률·수치 변경 시 코드와 툴팁(`ability-texts.ko.json`)을 반드시 일치.
- 게임 내에서 직접 확인하지 않은 것은 "검증 완료"라고 쓰지 않는다.

---

## 8. 관련 위치 (운영자 PC)
- ASTRAL 모드 소스: `C:\Users\User\Documents\Codex\2026-11-11\referenced-chatgpt-conversation-this-is-an\outputs\ai-jobs` (빌드 결과: `build\libs\`)
- 이 저장소 로컬 클론: `C:\Users\User\Desktop\Sunlitsky\astral-pack`
- CurseForge 인스턴스: `C:\Users\User\curseforge\minecraft\Instances\SSTEAM 1.9`
- 플레이어 게임 폴더: `%APPDATA%\.astralclass` (로그: `logs\latest.log`)

## 9. 신규 모드 도입 검토 (2026-11-30)

Minecraft 1.21.1 / Fabric Loader 0.20.1 / Kilt 21.1.19에서 세 후보의 배포 등록을 보류했다. 공개 배포 JAR의 `META-INF/neoforge.mods.toml`과 언어 파일을 확인했다. 아래 필수 의존성은 모두 클라이언트와 서버에 적용된다.

| 후보 (1.21.1 NeoForge) | JAR에 선언된 필수 의존성 | 현재 팩에서 확인할 사항 |
|---|---|---|
| [Ars Nouveau 5.14.0](https://www.curseforge.com/minecraft/mc-mods/ars-nouveau/files/9924713) | NeoForge 21.0.86-beta 이상, Curios `[1.19-5.0.7.1,)`, GeckoLib 4.2.1 이상 | 팩에는 NeoForge Curios 9.5.1과 Fabric GeckoLib 4.9.3이 있다. Kilt의 GeckoLib 연동을 포함해 주문·Curios 슬롯·필경대가 이 버전 조합에서 동작하는지 확인해야 한다. Patchouli는 이 JAR의 필수 의존성 목록에 없다. |
| [Bosses'Rise 2.1.2](https://www.curseforge.com/minecraft/mc-mods/bossesrise/files/8123167) | Minecraft 1.21.1, NeoForge 21.1.209 이상, GeckoLib 4.8.2 이상 5 미만 | Fabric GeckoLib 4.9.3은 숫자 범위에 든다. Kilt 이슈에 1.21.1 아이템 텍스처 누락이 보고돼 있어 열쇠와 보스 렌더링을 확인해야 한다. [Kilt 이슈 #900](https://github.com/KiltMC/Kilt/issues/900) |
| [Qliphoth Awakening 3.2](https://www.curseforge.com/minecraft/mc-mods/qliphoth-awakening/files/8373639) | Minecraft 1.21.1 이상 1.22 미만, NeoForge 21.1 이상, FDLib 1.0.8 이상 2.0.0 미만 | 현재 팩에 FDLib가 없다. [FDLib 1.0.9](https://www.curseforge.com/minecraft/mc-mods/fdlib/files/7844741)는 범위에 드는 1.21.1 NeoForge 빌드이며 NeoForge 21.1.0 이상을 요구한다. Kilt에서 FDLib와 후보 모드를 함께 구동할 근거가 아직 없다. |

저장소의 Kilt JAR은 NeoForge API 버전을 `21.1.265`로 표시한다. 세 후보 및 FDLib의 NeoForge 최소 버전은 이 값의 범위에 든다. Kilt는 Fabric GeckoLib를 우선하는 클라이언트 연동을 포함한다. 버전 범위와 연동 코드만으로는 전체 팩의 시작, 렌더링, 네트워크 및 저장 동작을 확인할 수 없다. [Kilt 21.1.19 릴리스](https://github.com/KiltMC/Kilt/releases/tag/v21.1.19) · [API 버전 상수](https://github.com/KiltMC/Kilt/blob/v21.1.19/src/main/kotlin/xyz/bluspring/kilt/loader/Constants.kt) · [GeckoLib 연동 코드](https://github.com/KiltMC/Kilt/blob/v21.1.19/compat/fabric-compats/src/main/kotlin/xyz/bluspring/kilt/compat/fabric/KiltFabricCompatsKnitExtension.kt)

Ars Nouveau에는 `assets/ars_nouveau/lang/ko_kr.json`이 포함돼 있다. Bosses'Rise와 Qliphoth Awakening에는 해당 빌드의 한국어 파일이 없으며, 추후 번역을 추가할 경로는 각각 `assets/block_factorys_bosses/lang/ko_kr.json`, `assets/fdbosses/lang/ko_kr.json`이다. 출시 후보의 원본 언어 키와 형식 지정자를 기준으로 작업한다.

운영 환경에서는 현재 팩으로 계속 플레이한다. 보스 콘텐츠는 이미 매니페스트에 있는 [Bosses of Mass Destruction 1.10.2](https://modrinth.com/mod/bosses-of-mass-destruction/changelog?page=1)를 이용할 수 있다. 세 후보 자체를 먼저 체험하려면 새 월드를 사용하는 별도 NeoForge 1.21.1 클라이언트와 서버에서 각 모드의 공식 JAR 및 필수 의존성 조합을 확인한다.

### 같은 Fabric/Kilt 구성으로 수동 테스트

1. 별도 Fabric 1.21.1 / Loader 0.20.1 클라이언트와 전용 서버에 현재 매니페스트의 클라이언트·서버별 모드 구성을 준비한다. 서버는 로컬 테스트 주소와 새 월드를 사용한다. 먼저 후보 없이 양쪽을 시작하고 접속한 뒤 종료한다.
2. 위 표의 후보를 한 번에 하나씩 양쪽에 같은 JAR로 넣는다. Qliphoth Awakening은 FDLib도 함께 넣는다. GeckoLib가 필요한 두 후보는 기존 Fabric GeckoLib로 먼저 확인하고, 같은 ID의 NeoForge GeckoLib를 동시에 넣지 않는다. 운영 매니페스트를 읽는 자동 업데이터의 관리 폴더에서는 테스트 JAR가 백업으로 이동할 수 있으므로 별도 테스트 인스턴스에서 직접 시작한다.
3. 양쪽 로그에서 의존성, Mixin, 레지스트리, 접속 오류를 확인한다. Ars Nouveau는 주문서·주문 시전·Curios 슬롯·필경대 및 한국어 표시를 확인한다. Bosses'Rise는 열쇠의 인벤토리·손 렌더링, 던전과 보스 단계 및 보상을 확인한다. Qliphoth Awakening은 코덱스·보스 소환·단계 전환·보상을 확인한다.
4. 서버 재시작 후 재접속해 아이템·진행 상태가 보존되는지 확인한다. 성공한 정확한 JAR 조합과 로그를 기록하고, 개별 테스트를 통과한 조합도 함께 설치한 상태로 한 번 더 검증한다.

## 10. 0.17.11 호환 배포

이 항목은 위 도입 검토 이후 결과를 기록한다. 수정된 Kilt, Java 21의 `jdk.incubator.vector` 모듈 및 수동 접속을 적용한 격리 구성에서 세 후보를 동시에 구동했다. 운영자가 별도로 실제 접속 성공을 확인했다. 변경된 두 Kilt 클래스의 소스 패치와 재현 도구는 [tools/kilt-compat](tools/kilt-compat/)에 있다.

`compat-0.17.11` 브랜치의 실행기와 서버 ZIP은 이 브랜치의 매니페스트를 고정으로 사용한다. `main`의 기존 실행기와 매니페스트는 0.17.10 채널에 남아 있다. 운영 서버 전환 전에는 새 실행기를 기존 운영 서버에 접속시키지 않는다. 기존 CurseForge 인스턴스에서 이 브랜치의 매니페스트를 재생성할 때는 먼저 0.17.11 목록에 맞춰 클라이언트 전용 모드 여섯 개를 갱신한다.
