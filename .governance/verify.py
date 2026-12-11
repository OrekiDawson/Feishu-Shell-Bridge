"""仅验证已提交快照完整性，不证明规则时效。"""
import hashlib
import json
import re
from pathlib import Path

治理目录 = Path(__file__).resolve().parent
版本锁 = json.loads((治理目录 / 'rules.lock.json').read_text(encoding='utf-8'))
预期摘要 = 版本锁.get('sha256')
if not isinstance(预期摘要, str) or not re.fullmatch(r'[0-9a-f]{64}', 预期摘要):
    raise SystemExit('FAIL: 锁定记录中的快照哈希无效')
快照 = (治理目录 / 'user-rules.md').read_bytes()
实际摘要 = hashlib.sha256(快照).hexdigest()
if 实际摘要 != 预期摘要:
    raise SystemExit(f'FAIL: 快照哈希不匹配（预期 {预期摘要}，实际 {实际摘要}）')
首段 = 快照.decode('utf-8').splitlines()[:3]
版本声明 = re.fullmatch(r'版本：([^。\s]+)。只读执行摘录，项目特有约束继续有效。', 首段[2]) if len(首段) == 3 else None
if 版本声明 is None or 版本声明.group(1) != 版本锁.get('version'):
    raise SystemExit('FAIL: 快照声明的版本与版本锁不一致')
print(f'PASS: 快照 {版本声明.group(1)} 完整性校验通过，实际哈希 {实际摘要}')
print('规则时效须由授权维护者独立核验并绑定已审核摘要。')
