# AI-RAG-LIVE-01 tasks（UAT；AI-READY-UAT-01）

> 生产就绪 = UAT；指标适度，无硬门槛。

- [ ] T1 baseline：`ai_kb_current`/`ai_kb_v*`/`ai:rag:current`/AI pod/build 日志/hit@5
- [ ] T2 crash/restart：delete AI pod → 新 pod → last good index → hit@5 不降
- [ ] T3 build：`RAG_BUILD_FORCE=true` Job → 新版本/`_current`/AI pods reload
- [ ] T4 rollback：alias + cache + pointer → 上一版本 → hit@5 恢复
- [ ] T5 metrics/日志/DB/Redis 快照
- [ ] T6 evidence.md 绑定 HEAD
- [ ] T7 R3 审查；人类批准
