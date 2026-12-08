# Code scan admission

DataSource API の更新前に `20261209_code_scan_admission.sql` を適用してください。
Project・スキャン種類ごとに1時間に1回、1実行100リポジトリまで受け付けます。
Gitleaks・Dependency・CodeScan はそれぞれ枠を持ち、全体でProjectあたり最大300ジョブ/時です。
同じ種類ではGitHub設定を変えても枠をリセットしません。
受付後の失敗も枠を消費します。上限超過は対象を切り捨てず要求全体を拒否します。
既存の実行中状態は24時間以内なら再投入を拒否し、停止した実行は24時間後に再受付できます。
