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
标题格式 = re.compile(r'^ {0,3}#{1,6}(?:[ \t]|$)')
围栏格式 = re.compile(r'^ {0,3}(`{3,}|~{3,})(.*)$')
声明格式 = re.compile(r'^ {0,3}版本：[ \t]*([^。\s]+)(?=[。\s]|$)')
快照行 = iter(快照.decode('utf-8').lstrip().splitlines())
首行 = next(快照行, '')
候选版本 = []
结束围栏 = None
if 标题格式.match(首行):
    for 行 in 快照行:
        if 结束围栏 is not None:
            if 结束围栏.fullmatch(行):
                结束围栏 = None
            continue
        起始围栏 = 围栏格式.match(行)
        if 起始围栏:
            标记, 说明 = 起始围栏.groups()
            if 标记[0] == '~' or '`' not in 说明:
                结束围栏 = re.compile(rf' {{0,3}}{标记[0]}{{{len(标记)},}}[ \t]*')
                continue
        if 标题格式.match(行):
            break
        声明 = 声明格式.match(行)
        if 声明:
            候选版本.append(声明.group(1))
if 候选版本 != [版本锁.get('version')]:
    raise SystemExit('FAIL: 快照声明的版本与版本锁不一致')
print(f'PASS: 快照 {候选版本[0]} 完整性校验通过，实际哈希 {实际摘要}')
print('规则时效须由授权维护者独立核验并绑定已审核摘要。')
