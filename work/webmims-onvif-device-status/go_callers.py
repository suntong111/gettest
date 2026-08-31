import struct, sys
from bisect import bisect_right
from elftools.elf.elffile import ELFFile
from capstone import Cs, CS_ARCH_X86, CS_MODE_64

path, target_name = sys.argv[1], sys.argv[2]
with open(path, 'rb') as fp:
    elf = ELFFile(fp); pcln = elf.get_section_by_name('.gopclntab').data(); ts=elf.get_section_by_name('.text'); text=ts.data(); base=ts['sh_addr']
ptr=pcln[7]; n=int.from_bytes(pcln[8:8+ptr],'little'); funcs=[]
for i in range(n):
    o=8+ptr+i*ptr*2; ent=int.from_bytes(pcln[o:o+ptr],'little'); fo=int.from_bytes(pcln[o+ptr:o+2*ptr],'little')
    if fo+ptr+4>len(pcln): continue
    no=struct.unpack_from('<i',pcln,fo+ptr)[0]
    if not 0<=no<len(pcln): continue
    z=pcln.find(b'\0',no)
    if z<0: continue
    funcs.append((ent,pcln[no:z].decode('utf8','replace')))
funcs.sort(); starts=[x[0] for x in funcs]
targets=[x for x in funcs if target_name in x[1]]
print('TARGETS', targets)
want={x[0] for x in targets}; md=Cs(CS_ARCH_X86,CS_MODE_64)
for ins in md.disasm(text,base):
    if ins.mnemonic!='call' or not ins.op_str.startswith('0x'): continue
    try: dst=int(ins.op_str,16)
    except: continue
    if dst not in want: continue
    i=bisect_right(starts,ins.address)-1
    print(f'{ins.address:#x} caller={funcs[i][1]} start={funcs[i][0]:#x} -> {dst:#x}')
