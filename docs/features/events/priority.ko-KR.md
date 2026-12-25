# 우선순위와 동시 수집

[🇺🇸 English](priority.md) / [🇰🇷 한국어](priority.ko-KR.md)

이벤트 엔진은 [TOML 설정](../config/toml.ko-KR.md)의 `event.priority`에 나열된 활성 이벤트만 생성해 평가한다.

## 동시 정보 수집

조건을 평가하기 전에 외부 API 조회가 필요한 활성 이벤트([`weather`](weather.ko-KR.md), [`holiday`](holiday.ko-KR.md))를 각각 별도 고루틴으로 동시에 실행한다. 외부 조회 중 하나라도 실패하면 Gravatar를 수정하지 않고 오류를 모아 반환한다.

## 우선순위 탐색

외부 정보 수집이 완료되면 `event.priority` 순서대로 이벤트를 순회한다. 아래 두 조건을 모두 충족할 때만 이벤트가 선택된다.

1. 현재 시각 또는 외부 상태가 이벤트 조건과 `allowed` 필터에 일치한다.
2. [아바타 디렉토리](../config/avatars.ko-KR.md)에 대응하는 이미지 파일이 존재한다.

가장 먼저 일치한 이벤트가 선택되고 탐색이 종료된다. 조건은 일치하지만 로컬 이미지 파일이 없으면 `event.priority`의 다음 이벤트로 계속 탐색한다.
