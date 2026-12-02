# ASTRAL CLASS 업데이트 저장소

ASTRAL 실행기가 이 저장소의 `manifest.json`을 읽어 플레이어 PC를 자동 업데이트합니다.

## 0.18.2 실행기 업데이트

- 숫돌의 인챈트 추출 비용을 정렬 버튼 위로 옮겼습니다. [수정본 소스 및 빌드 방법](tools/grindstone-cost-layout/README.md)

## 0.18.1 실행기 업데이트

- [Grind Enchantments 4.0.0](https://modrinth.com/mod/grind-enchantments/version/fQ1HXxD4)을 실행기에 추가해 숫돌에서 인챈트 추출에 필요한 경험치 레벨을 표시합니다.

## 0.17.21 운영 서버 업데이트

- [Too Cheap! 1.4.1](https://modrinth.com/mod/too-cheap/version/B9F9mipV)을 서버와 실행기에 적용합니다. 모루의 40레벨 제한을 풀되 필요한 경험치와 기존 비용 계산은 유지합니다.

## 0.17.20 운영 서버 업데이트

- [서기관 호환 패치 1.0.1](download/astral-ars-scribes-compat-1.0.1.jar)은 서버 전용입니다. 기존 1.0.0을 교체하고 경제 보호 승인 목록을 갱신합니다. 주입 챔버에서 아이템을 꺼낼 때 발생하던 서버 오류를 수정합니다. SHA-256 `a3cb1d297e9bae967c38be19b647314af90fbf61b1d2bfc9a9cb758d18584827`.

- [Chunk Loaders 1.2.9](https://modrinth.com/mod/chunk-loaders/version/gC8IvJwh)와 SuperMartijn642 Core Lib 및 Config Lib를 서버와 클라이언트에 적용합니다.
- [코러스링 호환 JAR](download/astral-chorusling-compat-1.0.0.jar)은 Legendary Monsters 2.2.4를 사용하는 서버의 mods 폴더에만 추가합니다. SHA-256은 `77b8d175d358cce710f6ccfb9cce734cada30a7a531ebc631da958dc6f1cf675`입니다. 서버의 경제 보호 승인 목록도 갱신해야 합니다.

## 0.17.16 운영 서버 업데이트

- [Enchancement](https://modrinth.com/mod/enchancement/version/YeiApIhe)는 서버와 클라이언트에 적용합니다. 기본 제공 설정은 기존 인챈트의 레벨과 개수 제한을 유지합니다.
- [Grind Enchantments](https://modrinth.com/mod/grind-enchantments/version/fQ1HXxD4)는 운영 서버에만 설치합니다.
- F3와 HUD 표시 호환을 위해 클라이언트 목록에서 ImmediatelyFast를 제거했습니다.

## 0.17.14 운영 서버 업데이트

- [Straw Golem Updated 2.2.2](https://modrinth.com/mod/straw-golem-rebaled-updated/version/JS637pFx)는 서버와 실행기에 적용하며 기존 GeckoLib를 사용합니다.
- [Dungeons and Taverns v4.4.4](https://modrinth.com/datapack/dungeons-and-taverns/version/9Dw6hgJA)는 서버의 월드 데이터팩으로 적용합니다. 구조물은 아직 생성되지 않은 청크에서 나타납니다.

## 0.17.13 운영 서버 업데이트

- [Chunky 1.4.23 Fabric](https://modrinth.com/plugin/chunky/version/RVFHfo1D)은 서버의 mods 폴더에만 설치합니다. 설치 후 관리자가 범위를 지정해야 청크 생성을 시작합니다.
- 운영 서버가 전송하는 번역팩은 [ASTRAL-Korean-0.17.13.zip](resourcepack/ASTRAL-Korean-0.17.13.zip)이며 SHA-1은 `5802abc0e55506321bb343116b3c32e405231c1d`입니다. 기존 번역에 Bosses’Rise, Qliphoth Awakening, FDLib의 주요 문구를 추가했습니다.

## 0.17.11 호환 배포

- [Windows 실행기 1.1.0](https://github.com/jun5289/astral-pack/raw/refs/heads/compat-0.17.11/download/ASTRAL-Launcher-0.17.11.zip)
- [서버용 ZIP](https://github.com/jun5289/astral-pack/raw/refs/heads/compat-0.17.11/download/ASTRAL-Server-0.17.11.zip)
- [0.17.11 목록 생성기](https://github.com/jun5289/astral-pack/raw/refs/heads/compat-0.17.11/download/astral-packtool-0.17.11.exe)
- [서버 경제 보호 호환판 0.2.0](https://github.com/jun5289/astral-pack/raw/refs/heads/compat-0.17.11/download/ASTRAL-Economy-Compatibility-0.2.0.zip)

새 실행기는 `compat-0.17.11` 브랜치의 목록을 사용합니다. **[게임 설치 위치 변경]**에서 선택한 위치 아래에 전용 게임 폴더를 만듭니다. 공식 런처의 **ASTRAL CLASS** 설치에서 게임을 실행하고 로딩이 끝나면 멀티플레이에서 서버에 접속합니다. 운영 서버도 0.17.11 목록을 적용한 뒤 접속하세요. 목록을 다시 만들 때는 내려받은 0.17.11 목록 생성기를 저장소 루트에서 실행합니다. 아래 기존 다운로드 링크는 0.17.10 채널을 계속 사용합니다.

- `pack.json` — 팩 설정 (버전, 서버 주소, Fabric 버전, CurseForge 인스턴스 경로)
- `notice.txt` — 실행기에 표시되는 공지/패치 노트
- `files/` — 직접 올리는 파일 (ASTRAL CLASS jar, 기본 config)
- `auto/` — packtool 이 자동 생성 (직접 수정 금지)
- `manifest.json` — packtool 이 자동 생성

업데이트: 모드 수정 → `astral-packtool.exe` 더블클릭 → GitHub Desktop 에서 Commit → Push

## 플레이어 다운로드
실행기: https://github.com/jun5289/astral-pack/raw/main/download/ASTRAL-Launcher.zip

## 서버 버킷
서버용: https://github.com/jun5289/astral-pack/raw/main/download/ASTRAL-Server.zip
(start.bat 실행 시 서버용 모드만 자동 업데이트, 월드/설정은 건드리지 않음 — 자세한 내용은 zip 안 서버_사용법.txt)

## 인수인계
전체 구성, 운영 절차, 현재 상태, 남은 과제: [HANDOVER.md](HANDOVER.md)
