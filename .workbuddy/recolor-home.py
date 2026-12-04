import re, sys, colorsys, collections

PATH = '/Volumes/gavinssd/WorkSpace/AiSpace/moligate/web/src/styles/index.css'
START, END = 654, 2314

KEEP = {'#ffffff', '#f97316', '#16a34a', '#d97706', '#2563eb', '#64748b',
        '#6b9fb8', '#8d708f', '#000000'}
OVERRIDE = {
    '#1b293b':'#0a0a0a', '#12283b':'#0a0a0a', '#29384b':'#404040',
    '#2c3b4e':'#404040', '#184858':'#404040', '#123d4a':'#404040',
    '#173f51':'#404040', '#1f5c61':'#404040',
    '#687486':'#606060', '#607786':'#606060', '#516c7a':'#606060',
    '#55717c':'#606060', '#446272':'#606060', '#586b7c':'#606060',
    '#718092':'#606060', '#8996a1':'#606060', '#8b969f':'#606060',
    '#8d99a3':'#606060', '#9aa4ad':'#606060', '#9b9387':'#606060',
    '#5f7f7d':'#606060', '#bdb5a7':'#a3a3a3', '#85aab2':'#a3a3a3',
    '#a8bdc4':'#a3a3a3', '#9db8d8':'#a3a3a3',
    '#0e7184':'#379ae9', '#0b5d6d':'#2a86dd', '#2f8179':'#379ae9',
    '#286d68':'#2a86dd', '#3b9487':'#2a86dd', '#2f9a81':'#2a86dd',
    '#2d927d':'#2a86dd', '#168696':'#2a86dd', '#2767b1':'#2a86dd',
    '#9bcac6':'#bcdcfa', '#8ec9bd':'#bcdcfa', '#8bc2bb':'#bcdcfa',
    '#8ebbc0':'#bcdcfa', '#b9d8d0':'#d6eafc', '#b8d7d9':'#d6eafc',
    '#e8673e':'#379ae9', '#e55c36':'#379ae9', '#e76642':'#379ae9',
    '#d85b36':'#2a86dd', '#d95b35':'#2a86dd', '#d2512f':'#2a86dd',
    '#c4502f':'#2a86dd', '#df5933':'#2a86dd', '#db6039':'#2a86dd',
    '#d95733':'#2a86dd', '#d94e29':'#2a86dd', '#e95d36':'#2a86dd',
    '#e95c34':'#2a86dd', '#e36740':'#2a86dd', '#e75b35':'#2a86dd',
    '#e75d35':'#2a86dd', '#d46c0a':'#d97706',
    '#f06f45':'#5fb0f0', '#f87d56':'#5fb0f0', '#f67a4d':'#5fb0f0',
    '#ff8961':'#5fb0f0', '#f78259':'#5fb0f0', '#f98155':'#5fb0f0',
    '#ff8b62':'#5fb0f0', '#f16f45':'#5fb0f0', '#e78d6d':'#5fb0f0',
    '#ae4d42':'#1c6fd0', '#a44d38':'#1c6fd0', '#bc4629':'#1c6fd0',
    '#d45d4e':'#1c6fd0', '#0e9b8c':'#009966',
    # 深色阴影（旧青绿/暖棕）→ 中性
    '#143544':'#0a0a0a', '#253d3d':'#0a0a0a', '#622414':'#1a1a1a',
    '#253141':'#0a0a0a', '#252f3d':'#0a0a0a', '#1a2534':'#0a0a0a',
}

def ramp(light):
    if light >= 0.985: return '#ffffff'
    if light >= 0.955: return '#fafafa'
    if light >= 0.90:  return '#f5f5f5'
    if light >= 0.84:  return '#e5e5e5'
    if light >= 0.75:  return '#d4d4d4'
    if light >= 0.60:  return '#a3a3a3'
    if light >= 0.42:  return '#606060'
    if light >= 0.22:  return '#404040'
    return '#0a0a0a'

def blueramp(light):
    if light >= 0.95: return '#e8f3fd'
    if light >= 0.88: return '#d6eafc'
    if light >= 0.80: return '#bcdcfa'
    if light >= 0.70: return '#7cc0f2'
    if light >= 0.58: return '#379ae9'
    if light >= 0.46: return '#2a86dd'
    if light >= 0.34: return '#1c6fd0'
    return '#1259ad'

def map_rgb(r, g, b):
    h = '#%02x%02x%02x' % (r, g, b)
    if h in KEEP: return h
    if h in OVERRIDE: return OVERRIDE[h]
    hh, light, ss = colorsys.rgb_to_hls(r/255, g/255, b/255)
    hue = hh * 360
    if light >= 0.93: return ramp(light)
    if ss < 0.25: return ramp(light)
    if light < 0.34: return ramp(light)
    if hue < 80 or 140 <= hue < 215: return blueramp(light)
    return h

def convert(hexstr):
    h = hexstr.lower()
    if len(h) == 4:                       # #abc
        h = '#' + ''.join(c*2 for c in h[1:])
    if len(h) == 9:                       # #rrggbbaa
        base = map_rgb(*[int(h[i:i+2], 16) for i in (1, 3, 5)])
        return base + h[7:9]
    return map_rgb(*[int(h[i:i+2], 16) for i in (1, 3, 5)])

def main():
    apply = '--apply' in sys.argv
    lines = open(PATH, encoding='utf-8').read().split('\n')
    table = collections.Counter()
    rgb_re = re.compile(r'rgb\(\s*(\d+)[ ,]+(\d+)[ ,]+(\d+)\s*(/\s*[\d.]+%?)?\s*\)')

    def convert_text(text):
        def hex_repl(m):
            old = m.group(0); new = convert(old)
            table[old.lower() + ' → ' + new.lower()] += 1
            return new
        text = re.sub(r'#[0-9a-fA-F]{8}\b|#[0-9a-fA-F]{6}\b|#[0-9a-fA-F]{3}\b(?![0-9a-fA-F])', hex_repl, text)
        def rgb_repl(m):
            r, g, b = (int(m.group(i)) for i in (1, 2, 3))
            alpha = m.group(4) or ''
            new = map_rgb(r, g, b)
            nr, ng, nb = (int(new[i:i+2], 16) for i in (1, 3, 5))
            out = 'rgb(%d %d %d%s)' % (nr, ng, nb, (' ' + alpha.strip()) if alpha else '')
            table['rgb(%d %d %d%s) → rgb(%d %d %d)' % (r, g, b, alpha, nr, ng, nb)] += 1
            return out
        return rgb_re.sub(rgb_repl, text)

    for i in range(START-1, min(END, len(lines))):
        lines[i] = convert_text(lines[i])

    n_changed = sum(n for k, n in table.items() if k.split(' → ')[0] != k.split(' → ')[1])
    print(f"命中 {sum(table.values())} 处，改动 {n_changed} 处，涉及 {len(table)} 种取值\n")
    for k, n in sorted(table.items(), key=lambda kv: (-kv[1], kv[0])):
        old, new = k.split(' → ')
        print(f"  {old:<34} {'→ ' + new if old != new else '  (保持)':<16} ×{n}")
    if apply:
        open(PATH, 'w', encoding='utf-8').write('\n'.join(lines))
        print("\n已写入 index.css")

main()
