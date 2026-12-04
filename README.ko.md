# mux

[English](README.md) | 한국어 | [简体中文](README.zh-CN.md)

**실시간 미리보기와 AI 에이전트 감지를 지원하는 tmux 세션 관리 TUI입니다.**

![데모](assets/demo.gif)

## 설치

```bash
# 설치 방법 중 하나를 선택하세요
curl -sSL https://raw.githubusercontent.com/Stillmake/mux/main/install.sh | bash
# 또는
brew install stillmake/tap/mux
# 또는
go install github.com/Stillmake/mux/cmd/mux@latest
```

## 해결하려는 문제

AI를 활용한 개발에서는 여러 세션을 동시에 실행할 수 있습니다.

- **세션 1**: Claude Code로 기능 개발
- **세션 2**: Codex로 테스트 검토
- **세션 3**: 개발 서버 실행
- **세션 4**: 다른 Claude 세션에서 모듈 리팩터링

tmux의 기본 `choose-session`은 세션 이름만 보여주므로 어떤 Claude 세션이 입력을 기다리는지, 어떤 세션이 실행 중인지 바로 알기 어렵습니다. mux는 전환 전에 세션 내용을 보여줍니다.

- 세션 출력을 미리 봅니다.
- Claude, Codex, Gemini 등 AI 에이전트를 감지합니다.
- Git 브랜치를 표시하고 worktree를 구분합니다.
- Claude Code의 토큰 사용량과 예상 비용을 표시합니다.
- tmux 팝업에서 mux를 엽니다.
- 키보드로 탐색하고 필터링하며, 키보드나 마우스로 정렬, 너비 조절, 세션 종료를 수행합니다.

## 사용법

`mux`를 실행하면 세션 관리자가 열립니다. tmux 팝업으로 열려면 키 바인딩을 설정하고 설정을 다시 불러오세요.

```bash
mux setup-keybind              # prefix + m
tmux source-file ~/.tmux.conf
```

`mux popup`으로 팝업을 직접 열 수도 있습니다. 팝업 모드에는 tmux 3.2 이상이 필요합니다.

tmux 상태 표시줄에 AI 에이전트를 표시하려면 `~/.tmux.conf`에 다음을 추가하세요.

```tmux
set -g status-right '#(mux status)'
```

### 단축키

| 키 | 동작 |
|---|---|
| `j` / `k` | 아래 / 위로 이동 |
| `g` / `G` | 처음 / 끝으로 이동 |
| `Enter` | 선택한 세션에 연결 |
| `n` | 새 세션 생성 |
| `r` | 세션 이름 변경 |
| `x` | 세션 삭제 (확인 필요) |
| `/` | 이름 또는 경로로 필터링 |
| `s` / `Sort` 클릭 | 정렬 순서 변경 (이름 / 활동 시간 / 생성 시간 ↑ / ↓) |
| `-` / `+` | 세션 목록 너비 축소 / 확대 |
| `Esc` | 필터 지우기 / 취소 |
| `q` | 종료 |

정렬 순서와 패널 비율은 `$XDG_STATE_HOME/mux/state.stillmake.json`에 저장됩니다 (기본 경로: `~/.local/state/mux/state.stillmake.json`).

## 요구 사항

- tmux (팝업 모드에는 3.2 이상 필요)
- Linux 또는 macOS

## 기여

[CONTRIBUTING.md](CONTRIBUTING.md)를 참고하세요.

현재 tmux 세션으로 데모 GIF와 스크린샷을 다시 만들려면 VHS, ttyd, ffmpeg, Chrome 또는 Chromium을 설치한 뒤 `scripts/record-demo.sh`를 실행하세요. 녹화에는 세션 이름, 경로, 터미널 출력이 포함될 수 있습니다. 임시 상태 디렉터리를 사용하므로 저장된 정렬 및 패널 설정은 변경되지 않습니다.

## 라이선스

[MIT](LICENSE)

## 릴리스

macOS에서 `scripts/release.sh vMAJOR.MINOR.PATCH`를 실행하면 macOS 바이너리를 서명 및 공증하고 릴리스를 게시하며 `stillmake/homebrew-tap`을 업데이트합니다. 스크립트는 `sm` asc 프로필 (`ASC_PROFILE`로 변경 가능)과 Developer ID Application 서명 ID를 사용합니다.
