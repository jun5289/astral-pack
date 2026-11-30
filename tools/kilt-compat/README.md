# Kilt 21.1.19 호환 수정

소스 기준은 [Kilt v21.1.19](https://github.com/KiltMC/Kilt/tree/v21.1.19)입니다. 이 디렉터리의 소스 패치는 빈 채널 등록 패킷을 건너뛰고 던전 몹 선택에 기본값을 사용합니다.

KiltSmokePatch.java는 Java 21과 ASM 9.10.1을 사용해 원본 JAR에서 같은 두 클래스를 수정합니다. 이 저장소의 [원본 JAR](../../auto/mods/Kilt-21.1.19.jar)을 입력으로 사용합니다.

`java -cp asm-9.10.1.jar KiltSmokePatch.java Kilt-21.1.19.jar Kilt-21.1.19-compat.jar`
