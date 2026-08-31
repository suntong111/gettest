import struct, sys
from elftools.elf.elffile import ELFFile
from capstone import Cs, CS_ARCH_X86, CS_MODE_64

path = sys.argv[1]
needles = sys.argv[2:]
with open(path, 'rb') as fp:
    elf = ELFFile(fp)
    pcln_sec = elf.get_section_by_name('.gopclntab')
    text_sec = elf.get_section_by_name('.text')
    pcln = pcln_sec.data()
    text = text_sec.data()
    text_addr = text_sec['sh_addr']

ptr = pcln[7]
nfunc = int.from_bytes(pcln[8:8+ptr], 'little')
funcs = []
for i in range(nfunc):
    off = 8 + ptr + i * ptr * 2
    entry = int.from_bytes(pcln[off:off+ptr], 'little')
    funcoff = int.from_bytes(pcln[off+ptr:off+ptr*2], 'little')
    if funcoff + ptr + 4 > len(pcln):
        continue
    nameoff = struct.unpack_from('<i', pcln, funcoff + ptr)[0]
    if not (0 <= nameoff < len(pcln)):
        continue
    end = pcln.find(b'\0', nameoff)
    if end < 0:
        continue
    name = pcln[nameoff:end].decode('utf-8', 'replace')
    funcs.append((entry, name))

funcs.sort()
by_addr = {addr:name for addr,name in funcs}
md = Cs(CS_ARCH_X86, CS_MODE_64)
for idx, (start, name) in enumerate(funcs):
    if not any(n in name for n in needles):
        continue
    end = funcs[idx+1][0] if idx+1 < len(funcs) else start + 4096
    a, b = start-text_addr, end-text_addr
    if a < 0 or b > len(text) or a >= b:
        continue
    print(f'\nFUNCTION {name} start={start:#x} end={end:#x} size={end-start}')
    for ins in md.disasm(text[a:b], start):
        comment = ''
        if ins.mnemonic == 'call' and ins.op_str.startswith('0x'):
            try:
                target = int(ins.op_str, 16)
                if target in by_addr:
                    comment = ' ; ' + by_addr[target]
            except ValueError:
                pass
        print(f'{ins.address:#x}\t{ins.mnemonic:<8}\t{ins.op_str}{comment}')
