import html, sys
E = html.escape

class Svg:
    def __init__(s, w, h, label):
        s.w, s.h, s.label = w, h, label
        s.bands, s.edges, s.boxes, s.over = [], [], [], []
        s.B = {}
    def band(s, x, y, w, h, cls, title, right="", num=None):
        c = {'b1':'c1','b2':'c2','b3':'c3','b4':'c4','b5':'c5'}[cls]
        o = f'<rect class="band {cls}" x="{x}" y="{y}" width="{w}" height="{h}" rx="14"/>'
        tx = x + 20
        if num:
            o += f'<text class="bandn {c}" x="{tx}" y="{y+30}">{num}</text>'; tx += 20
        o += f'<text class="bandt {c}" x="{tx}" y="{y+30}">{E(title)}</text>'
        if right:
            o += f'<text class="bandp" x="{x+w-20}" y="{y+30}" text-anchor="end">{E(right)}</text>'
        s.bands.append(o)
    def box(s, id, x, y, w, title, hue, rows, col=90):
        h = 36 + 20 * len(rows)
        o = f'<rect class="bx" x="{x}" y="{y}" width="{w}" height="{h}" rx="6"/>'
        o += f'<path class="hd {hue}" d="M{x} {y+28} V{y+6} a6 6 0 0 1 6 -6 H{x+w-6} a6 6 0 0 1 6 6 V{y+28} Z"/>'
        o += f'<text class="ttl" x="{x+12}" y="{y+19}">{E(title)}</text>'
        for i, r in enumerate(rows):
            name, val = r[0], r[1]
            cls = r[2] if len(r) > 2 else ''
            flag = r[3] if len(r) > 3 else None
            ty = y + 42 + 20 * i
            if i: o += f'<line class="sep" x1="{x}" y1="{ty-14}" x2="{x+w}" y2="{ty-14}"/>'
            o += f'<text class="fn" x="{x+12}" y="{ty}">{E(name)}</text><text class="ft {cls}" x="{x+col}" y="{ty}">{E(val)}</text>'
            if flag:
                o += f'<circle class="flagc" cx="{x+w-14}" cy="{ty-4}" r="8.5"/><text class="flagt" x="{x+w-14}" y="{ty}">{flag}</text>'
        s.boxes.append(o)
        s.B[id] = (x, y, w, h)
    # anchors
    def r(s, id, i): x, y, w, h = s.B[id]; return (x + w, y + 38 + 20 * i)
    def l(s, id, i): x, y, w, h = s.B[id]; return (x, y + 38 + 20 * i)
    def hl(s, id): x, y, w, h = s.B[id]; return (x, y + 14)
    def hr(s, id): x, y, w, h = s.B[id]; return (x + w, y + 14)
    def top(s, id, dx=None): x, y, w, h = s.B[id]; return (x + (w // 2 if dx is None else dx), y)
    def bot(s, id, dx=None): x, y, w, h = s.B[id]; return (x + (w // 2 if dx is None else dx), y + h)
    def arrow(s, x, y, d, f):
        p = {'r': f'{x},{y} {x-7},{y-4} {x-7},{y+4}', 'l': f'{x},{y} {x+7},{y-4} {x+7},{y+4}',
             'd': f'{x},{y} {x-4},{y-7} {x+4},{y-7}', 'u': f'{x},{y} {x-4},{y+7} {x+4},{y+7}'}[d]
        return f'<polygon class="{f}" points="{p}"/>'
    def curve(s, a, b, n, extra=''):
        (x1, y1), (x2, y2) = a, b
        m = (x1 + x2) / 2
        s.edges.append(f'<path class="e e{n} {extra}" d="M{x1} {y1} C{m} {y1},{m} {y2},{x2-7} {y2}"/><circle class="f{n}" cx="{x1}" cy="{y1}" r="3.2"/>' + s.arrow(x2, y2, 'r', f'f{n}'))
    def path(s, a, d, end, direction, n, extra=''):
        x1, y1 = a
        s.edges.append(f'<path class="e e{n} {extra}" d="M{x1} {y1} {d}"/><circle class="f{n}" cx="{x1}" cy="{y1}" r="3.2"/>' + s.arrow(end[0], end[1], direction, f'f{n}'))
    def lab(s, x, y, text, c):
        s.edges.append(f'<text class="elab c{c}" x="{x}" y="{y}">{E(text)}</text>')
    def flag(s, x, y, n):
        s.over.append(f'<circle class="flagc" cx="{x}" cy="{y}" r="8.5"/><text class="flagt" x="{x}" y="{y+4}">{n}</text>')
    def out(s):
        return (f'<figure>\n<svg viewBox="0 0 {s.w} {s.h}" width="{s.w}" height="{s.h}" role="img" aria-label="{E(s.label)}">\n'
                + '\n'.join(s.bands + s.edges + s.boxes + s.over) + '\n</svg>\n</figure>')

def key(items):
    o = '<div class="key">\n'
    for kind, text in items:
        if kind.isdigit(): sw = f'<span class="num">{kind}</span>'
        elif kind: sw = f'<span class="sw {kind}"></span>'
        else: sw = ''
        o += f'<div>{sw}<span>{text}</span></div>\n'
    return o + '</div>'

# ---------- 1. the shapes ----------
d = Svg(1260, 930, "The leaf's shapes as boxes of real fields: Held, Status, Resource, Effect, When and Event, with the rulebook's four kinds and its words below.")
d.band(10, 20, 1240, 420, 'b1', 'THE LEAF', 'mechanics, 194 lines; resources, 98 lines', '1')
d.band(10, 460, 1240, 450, 'b3', 'THE RULEBOOK', 'status, 358 lines; compile, 126; table, 173', '2')
d.box('held', 30, 70, 240, 'Held[D]', 'h1', [('each', 'Status[D]', 't1'), ('Give', 'replaces, or stacks'), ('End', 'those that match')], 70)
d.box('cond', 30, 190, 240, 'Status[D]', 'h1', [('Name', 'string'), ('Link, Given', 'carried, not read'), ('Again', 'replace or stack'), ('Resources', 'resources.Pool', 't1'), ('Effects', '[]Effect[D]', 't1'), ('EndsWhenEmpty', '[]string')], 120)
d.box('res', 30, 368, 240, 'resources.Pool', 'h1', [('each', 'Resource: Max, Have'), ('Apply', 'new Pool, or Short')], 70)
d.box('rule', 340, 70, 290, 'Effect[D]', 'h1', [('On', '[]Subject', 't3'), ('When', '[]When', 't1'), ('Drain', 'map[string]Amount', 'tn'), ('Fill', 'map[string]Amount', 'tn'), ('From', 'another held status'), ('Do', '[]D', 't3')], 70)
d.box('when', 690, 70, 280, 'When', 'h1', [('is', 'map[Facet][]Value', 't3'), ('holds', 'if every facet matches')], 70)
d.box('event', 690, 190, 280, 'Event', 'h1', [('Subject', 'Subject', 't3'), ('Facts', 'map[Facet]Value', 't3'), ('Numbers', 'map[string]int')], 80)
d.box('fire', 1000, 70, 240, 'Held.Fire(Event)', 'h1', [('returns', '[]D: what was done', 'tv'), ('and', 'Held: what remains', 'tv'), ('changes', 'nothing', 'tv')], 76)
d.box('check', 1000, 200, 240, 'Status.Check()', 'h1', [('refuses', 'undeclared resource', 'tv'), ('', 'unknown again', 'tv'), ('', 'start outside 0..Max', 'tv')], 76)
d.box('ends', 1000, 310, 240, 'Ends', 'h1', [('is', "the leaf's one event", 'tv'), ('fires', 'as a status ends', 'tv')], 60)
d.box('bonus', 30, 544, 200, 'Bonus', 'h3', [('Amount', 'int'), ('Dice', 'string', '', '2'), ('combine', 'Sum: add up', 'tv')], 84)
d.box('mode', 250, 544, 290, 'Mode', 'h3', [('Toward', 'advantage | disadvantage'), ('combine', 'Cancel: any of each', 'tv')], 84)
d.box('resist', 560, 544, 180, 'Resistance', 'h3', [('fields', 'none', 'tm'), ('combine', 'none yet', 'tx', '1')], 84)
d.box('fail', 760, 544, 180, 'AutoFail', 'h3', [('fields', 'none', 'tm'), ('combine', 'none yet', 'tx', '1')], 84)
d.box('words', 970, 544, 260, 'the words', 'h3', [('Subject', '10: attack, save, …', 'tv'), ('Facet', '8: ability, reach, …', 'tv'), ('Value', 'str, melee, yes, …', 'tv'), ('checked', 'when a status is read', 'tv', '3')], 76)
d.box('decode', 30, 668, 250, 'Book.Give(name, params)', 'h3', [('finds', 'the status by name', 'tv'), ('fills', 'its "$holes"', 'tv'), ('then', "the leaf's Check", 'tv')], 60)
d.box('apply', 300, 668, 240, 'Apply', 'h3', [('Status', 'a name in the book'), ('To', 'holder | a part'), ('With', 'fills its holes'), ('Link', 'ties it to others'), ('done by', 'the Table', 'tv')], 84)
d.box('endk', 30, 800, 250, 'End', 'h3', [('Status', 'a name, or'), ('Link', 'a link, or both'), ('To', 'a part | everyone'), ('done by', 'the Table', 'tv')], 84)
d.box('savek', 560, 800, 380, 'AskSave', 'h3', [('To', 'holder | a part'), ('Ability, DC', 'str, 11'), ('For', 'what the save is for'), ('then', 'fires save_result back at the asker', 'tv'), ('done by', 'the Table', 'tv')], 110)
d.box('deal', 560, 668, 180, 'DealDamage', 'h3', [('Amount', 'int'), ('Type', 'Value'), ('To', 'attacker'), ('done by', 'the Table: Dealt', 'tv')], 84)
d.box('move', 760, 668, 180, 'Move', 'h3', [('Away', 'giver'), ('Feet', 'speed'), ('done by', 'nobody', 'tx')], 84)
d.box('show', 970, 668, 260, 'Show', 'h3', [('What', 'flames'), ('done by', 'nobody', 'tx')], 84)
d.lab(970, 760, 'Apply, End, AskSave, DealDamage,', 3); d.lab(970, 775, 'Move and Show make something', 3); d.lab(970, 790, 'else happen.', 3)
x, y = d.bot('held'); d.path((x, y), 'V183', (x, 190), 'd', 1)
x, y = d.bot('cond', 60); d.path((x, y), 'V361', (x, 368), 'd', 1)
d.curve(d.r('cond', 4), d.hl('rule'), 1)
d.curve(d.r('rule', 1), d.hl('when'), 1)
a = d.l('rule', 2); d.path(a, 'H306 V402 H277', (270, 402), 'l', 'n', 'name')
a = d.l('rule', 3); d.path(a, 'H318 V422 H277', (270, 422), 'l', 'n', 'name')
d.lab(350, 250, 'Drain and Fill are one Change, handed to', 'n'); d.lab(350, 265, 'the pool. An Amount is an exact number,', 'n'); d.lab(350, 280, '"all", or a number the event carries.', 'n'); d.lab(350, 305, 'An exact drain that is short returns a', 'n'); d.lab(350, 320, 'typed error. Else says what that means.', 'n')
x, y = d.top('event'); d.path((x, y), 'V153', (x, 146), 'u', 'n', 'name')
d.lab(842, 173, 'checked against', 'n')
a = d.r('rule', 5)
d.edges.append(f'<path class="e e3 dash" d="M{a[0]} {a[1]} H656 V522 M130 522 H850"/><circle class="f3" cx="{a[0]}" cy="{a[1]}" r="3.2"/>')
for cx in (130, 395, 650, 850):
    d.edges.append(f'<path class="e e3 dash" d="M{cx} 522 V537"/>' + d.arrow(cx, 544, 'd', 'f3'))
d.lab(668, 400, 'Do holds the rulebook\'s kinds.', 3); d.lab(668, 415, 'The leaf never looks inside one.', 3)
x, y = d.top('words', 4); d.path((x, y), 'V340 H830 V273', (830, 266), 'u', 3, 'dot')
d.lab(1006, 410, 'the rulebook plugs', 3); d.lab(1006, 425, 'in its words', 3)
S1 = d.out()

# ---------- 2. sneak attack ----------
d = Svg(1260, 610, "Sneak attack filled in as one Status with one Resource and two Effects, then two hits in one turn and a turn start going through it.")
d.band(10, 20, 1240, 320, 'b1', 'THE DEFINITION, FILLED IN', 'sneak attack, as written in the tests')
d.band(10, 360, 1240, 230, 'b4', 'TWO HITS IN ONE TURN', 'Example_oncePerTurn')
d.box('cond', 30, 70, 230, 'Status', 'h1', [('Resources', '1', 'tv'), ('Effects', '2', 'tv')], 100)
d.box('res', 30, 200, 250, 'Resource "sneak_attack"', 'h1', [('Max', '1', 'tv'), ('Have', '1', 'tv')], 100)
d.box('rule', 340, 70, 290, 'Effect: the bonus', 'h1', [('On', 'damage', 'tv'), ('When', '4 sets, any one', 'tv', '1'), ('Drain', 'sneak_attack: 1', 'tv'), ('if short', 'does nothing', 'tm'), ('Do', '1', 'tv'), ('Fill', 'none', 'tm')], 70)
d.box('when', 690, 70, 540, 'When: four sets', 'h1', [('set 1', 'finesse yes; mode advantage', 'tv'), ('set 2', 'reach ranged; mode advantage', 'tv'), ('set 3', 'finesse yes; enemy_beside_target yes; mode advantage|normal', 'tv'), ('set 4', 'reach ranged; enemy_beside_target yes; mode advantage|normal', 'tv')], 66)
d.box('do', 690, 220, 240, 'Do: Bonus', 'h3', [('Dice', '"1d6"', 'tv'), ('Amount', '0', 'tm')], 80)
d.box('rule2', 970, 220, 260, 'Effect: refill', 'h1', [('On', 'turn_start', 'tv'), ('Fill', 'sneak_attack: 1', 'tv')], 60)
d.curve(d.r('cond', 1), d.hl('rule'), 1)
x, y = d.bot('cond', 60); d.path((x, y), 'V193', (x, 200), 'd', 1)
d.curve(d.r('rule', 1), d.hl('when'), 1)
d.curve(d.r('rule', 4), d.hl('do'), 3)
a = d.l('rule', 2); d.path(a, 'H310 V214 H287', (280, 214), 'l', 'n', 'name')
d.lab(350, 262, 'the drain names the resource', 'n')
d.box('ev', 30, 410, 280, 'Event', 'h4', [('Subject', 'damage', 'tv'), ('finesse', 'yes', 'tv'), ('mode', 'normal', 'tv', '2'), ('enemy_beside_target', 'yes', 'tx', '3')], 170)
d.box('h1', 350, 410, 270, 'first hit', 'h4', [('when', 'set 3 holds', 'tv'), ('cost', 'pays 1: Have 1 → 0', 'tv'), ('does', 'Bonus 1d6', 'tv')], 70)
d.box('h2', 660, 410, 270, 'second hit, same event', 'h4', [('when', 'set 3 holds', 'tv'), ('drain', 'short', 'tx'), ('so', 'does nothing', 'tv')], 70)
d.box('ts', 970, 410, 260, 'then turn_start', 'h4', [('effect', 'refill applies', 'tv'), ('gain', 'Have 0 → 1', 'tv')], 80)
d.curve(d.r('ev', 0), d.hl('h1'), 4); d.curve(d.r('h1', 0), d.hl('h2'), 4); d.curve(d.r('h2', 0), d.hl('ts'), 4)
d.lab(350, 560, 'Asking is the same Fire with its second result dropped: nothing is spent.', 4)
S2 = d.out()

# ---------- 3. rage ----------
d = Svg(1260, 590, "Rage filled in as one Status with one Resource and five Effects: three for what it gives and two for its upkeep. Then an attack and two turn ends going through it.")
d.band(10, 20, 1240, 350, 'b1', 'THE DEFINITION, FILLED IN', 'rage, as written in the tests')
d.band(10, 390, 1240, 180, 'b4', 'TWO TURNS', 'Example_rageEnds')
d.box('cond', 30, 70, 220, 'Status', 'h1', [('Resources', '1', 'tv'), ('Effects', '5', 'tv')], 100)
d.box('res', 30, 210, 240, 'Resource "continuation"', 'h1', [('Max', '1', 'tv'), ('Have', '0', 'tv')], 100)
d.box('r1', 310, 70, 290, 'Effect: strength rolls', 'h1', [('On', 'check, save', 'tv'), ('When', 'ability str', 'tv'), ('Do', 'Mode toward advantage', 't3')], 60)
d.box('r2', 620, 70, 290, 'Effect: melee damage', 'h1', [('On', 'damage', 'tv'), ('When', 'reach melee; ability str', 'tv'), ('Do', 'Bonus +2', 't3')], 60)
d.box('r3', 930, 70, 300, 'Effect: resistance', 'h1', [('On', 'damaged', 'tv'), ('When', 'type bludg.|pierc.|slash.', 'tv'), ('Do', 'Resistance', 't3')], 60)
d.box('r4', 310, 210, 290, 'Effect: refill', 'h1', [('On', 'attack, damaged', 'tv'), ('Fill', 'continuation: 1', 'tv')], 60)
d.box('r5', 620, 210, 290, 'Effect: pay to continue', 'h1', [('On', 'turn_end', 'tv'), ('if some', 'drain continuation', 'tv'), ('if empty', 'drain raging: it ends', 'tv')], 80)
d.curve(d.r('cond', 1), d.hl('r1'), 1)
d.curve(d.r('cond', 1), d.hl('r4'), 1)
x, y = d.bot('cond', 60); d.path((x, y), 'V203', (x, 210), 'd', 1)
a = d.l('r4', 1); d.path(a, 'H296 V284 H277', (270, 284), 'l', 'n', 'name')
a = d.l('r5', 1); d.path(a, 'H608 V334 H150 V293', (150, 286), 'u', 'n', 'name')
d.lab(310, 352, 'both name the same resource: an attack or a hit refills what each turn end spends', 'n')
d.lab(930, 230, 'The top three are what rage gives.', 'n'); d.lab(930, 245, 'The bottom two are its upkeep.', 'n')
d.box('e1', 30, 440, 370, 'the barbarian attacks', 'h4', [('effect', 'refill applies', 'tv'), ('gain', 'continuation 0 → 1', 'tv'), ('held', 'yes', 'tv')], 60)
d.box('e2', 440, 440, 370, 'turn_end', 'h4', [('effect', 'pay to continue applies', 'tv'), ('cost', 'pays 1: 1 → 0', 'tv'), ('held', 'yes', 'tv')], 60)
d.box('e3', 850, 440, 380, 'turn_end again, nothing done since', 'h4', [('continuation', 'empty', 'tx'), ('so', 'raging is drained', 'tv'), ('held', 'no: Fire leaves it out', 'tv')], 100)
d.curve(d.r('e1', 0), d.hl('e2'), 4); d.curve(d.r('e2', 0), d.hl('e3'), 4)
S3 = d.out()

# ---------- 4. one attack ----------
d = Svg(1260, 520, "One attack going through two creatures: the attack fires at the rogue and the ogre, their modes cancel, and the answer is carried on the damage event, where sneak attack pays.")
d.band(10, 20, 1240, 250, 'b4', 'THE ATTACK ROLL', 'Example_walk: a blinded rogue attacks a paralyzed ogre')
d.band(10, 290, 1240, 210, 'b4', 'THE HIT')
d.box('rogue', 30, 70, 230, 'the rogue holds', 'h1', [('1', 'blinded', 'tv'), ('2', 'sneak attack', 'tv')], 36)
d.box('ogre', 30, 180, 230, 'the ogre holds', 'h1', [('1', 'paralyzed', 'tv')], 36)
d.box('ea', 310, 70, 250, 'Event', 'h4', [('Subject', 'attack', 'tv'), ('Facts', "the rapier's", 'tv')], 80)
d.box('eb', 310, 180, 250, 'Event', 'h4', [('Subject', 'attacked', 'tv'), ('Facts', "the rapier's", 'tv')], 80)
d.box('fa', 610, 70, 300, 'rogue.Fire', 'h1', [('blinded', 'Mode toward disadvantage', 't3')], 92)
d.box('fb', 610, 180, 300, 'ogre.Fire', 'h1', [('paralyzed', 'Mode toward advantage', 't3')], 92)
d.box('cancel', 960, 120, 270, 'Cancel', 'h3', [('takes', 'both Modes', 'tv'), ('answer', 'normal', 'tv')], 70)
d.curve(d.hr('rogue'), d.hl('ea'), 4); d.curve(d.hr('ogre'), d.hl('eb'), 4)
d.curve(d.hr('ea'), d.hl('fa'), 4); d.curve(d.hr('eb'), d.hl('fb'), 4)
d.curve(d.r('fa', 0), d.hl('cancel'), 4); d.curve(d.r('fb', 0), d.l('cancel', 0), 4)
d.box('ed', 310, 340, 300, 'Event', 'h4', [('Subject', 'damage', 'tv'), ('Facts', "the rapier's, and", 'tv'), ('mode', 'normal', 'tv', '1'), ('enemy_beside_target', 'yes', 'tx', '2')], 170)
d.box('fd', 660, 340, 290, 'rogue.Fire', 'h1', [('sneak attack', 'pays 1', 'tv'), ('', 'Bonus 1d6', 't3')], 110)
d.box('sum', 1000, 340, 230, 'Sum', 'h3', [('takes', 'the Bonus', 'tv'), ('answer', '+0 and 1d6', 'tv')], 70)
a = d.r('cancel', 1); d.path(a, 'H1244 V310 H460 V333', (460, 340), 'd', 4)
d.lab(480, 304, "the attack's answer becomes a fact of the damage event", 4)
d.curve(d.r('ed', 0), d.hl('fd'), 4); d.curve(d.r('fd', 1), d.hl('sum'), 4)
d.lab(30, 370, 'Each creature hears the', 'n'); d.lab(30, 385, 'event from its own side.', 'n')
d.lab(30, 420, 'Without the paralysis:', 'n'); d.lab(30, 435, 'Cancel answers disadvantage,', 'n'); d.lab(30, 450, 'no when set holds, and', 'n'); d.lab(30, 465, 'damage adds nothing.', 'n')
S4 = d.out()

# ---------- 5. the survey ----------
d = Svg(1260, 1000, "A survey of features from levels 1 to 3 and some made-up items: those that fit today's shape on the left, and on the right each thing the shape lacks, with a line to the field it would change.")
d.band(10, 20, 1240, 960, 'b5', 'WHAT LEVELS 1 TO 3, AND SOME ITEMS, ASK OF THE SHAPE', 'survey_test.go, and the check on story 1859')
d.box('fits', 30, 70, 350, 'fits today, as data: written and run', 'h1', [
    ('Archery', '+2 on ranged attacks', 'tv'), ('Dueling', '+2, one weapon', 'tv'), ('Defense', '+1 armor class, armored', 'tv'),
    ('Shield of Faith', '+2 armor class', 'tv'), ('Bless', '1d4 on attacks, saves', 'tv'), ('Divine Favor', '1d4 weapon damage', 'tv'),
    ('Danger Sense', 'advantage, dex saves', 'tv'), ('Rage', 'all but its amount', 'tv'), ('Sneak Attack', 'all but its dice', 'tv'),
    ("Hunter's Mark", '1d6 on the marked', 'tv', '1'), ('Colossus Slayer', '1d8, once a turn', 'tv', '1'),
    ("Stormcaller's Ring", 'item: charges when hit', 'tv'), ("Coward's Buckler", 'item: +2 until attack', 'tv', '2')], 150)
d.box('awk', 30, 400, 350, 'fits, but said awkwardly', 'h1', [
    ('Dodging', 'ends at turn start', 'tv', '3'), ("Guiding Bolt", 'used once, then gone', 'tv', '4')], 150)
d.box('bonus', 410, 70, 190, 'Bonus', 'h3', [('Amount', 'int', 'tx'), ('Dice', 'string', 'tx')], 70)
d.box('rule', 410, 290, 190, 'Effect', 'h1', [('On', '[]Subject'), ('When', '[]When'), ('From', 'whose pool'), ('Drain', 'amounts'), ('Fill', 'amounts'), ('Do', '[]D')], 60)
d.box('res', 410, 670, 190, 'Resource', 'h1', [('Max', 'int'), ('Have', 'int')], 60)
G = 660; W = 570
d.box('g1', G, 70, W, 'an amount that is worked out', 'h9', [
    ('by level', 'Rage +2, +3, +4; Sneak Attack 2d6 at level 3', 'tv'), ('by ability', 'Unarmored Defense; Two-Weapon Fighting', 'tv'),
    ('by proficiency', 'Expertise; Jack of All Trades', 'tv'), ('by a resource', 'item: Thirsting Blade, 1d4 for each charge', 'tv'),
    ('by a spell slot', 'Divine Smite', 'tv')], 140)
d.box('g2', G, 220, W, 'the holder chooses', 'h9', [
    ('after the roll', 'Bardic Inspiration; Guidance', 'tv'), ('on a hit', 'Divine Smite', 'tv'), ('as a reaction', 'Protection; Warding Flare', 'tv')], 140)
d.box('g3', G, 330, W, "someone else's event", 'h9', [
    ('an ally is attacked', 'Protection; Warding Flare', 'tv'), ('an ally attacks', 'Wolf Totem: advantage near the holder', 'tv')], 170)
d.box('g5', G, 420, W, 'an ending with no cost', 'h9', [
    ('at turn start', 'Dodging; Reckless Attack', 'tv'), ('once used', "Guiding Bolt's mark; Help; True Strike", 'tv')], 140)
d.box('g6', G, 510, W, 'a new kind, the shape unchanged', 'h3', [
    ('critical range', 'Improved Critical', 'tv'), ('reroll the dice', 'Great Weapon Fighting', 'tv'),
    ('set a number', 'Unarmored Defense; the Martial Arts die', 'tv'), ('times 0 or 2', 'immunity; vulnerability', 'tv'),
    ('auto-crit, -succeed', 'Assassinate; item: Cloak of the Last Breath', 'tv')], 170)
d.box('g4', G, 660, W, 'a resource the creature owns', 'h9', [
    ('the reaction', 'Protection; Warding Flare; the opportunity attack', 'tv'), ('spell slots', 'Divine Smite', 'tv'),
    ('uses per rest', 'Rage; Second Wind; Action Surge; Channel Divinity', 'tv')], 140)
d.box('g8', G, 770, W, 'found by the items', 'h9', [
    ('need, not pay', "Coward's Buckler: its bonus must not spend the guard", 'tv'),
    ('or else do', "Gambler's Coin: advantage, then disadvantage next time", 'tv'),
    ('a fact that counts', "Berserker's Torc: +1 for each enemy beside you", 'tv')], 170)
d.box('g7', G, 880, W, 'not a push at all', 'h4', [
    ('grants an option', 'Cunning Action', 'tv'), ('a thing you do', 'Second Wind; Action Surge; Lay on Hands', 'tv')], 150)
def toL(a, b, n, extra=''):
    (x1, y1), (x2, y2) = a, b
    m = (x1 + x2) / 2
    d.edges.append(f'<path class="e e{n} {extra}" d="M{x1} {y1} C{m} {y1},{m} {y2},{x2+7} {y2}"/><circle class="f{n}" cx="{x1}" cy="{y1}" r="3.2"/>' + d.arrow(x2, y2, 'l', f'f{n}'))
toL(d.hl('g1'), d.r('bonus', 0), 'x')
toL(d.hl('g2'), d.hr('rule'), 'x')
toL(d.hl('g3'), d.r('rule', 0), 'x')
toL(d.hl('g5'), d.r('rule', 3), 'x')
toL(d.hl('g6'), d.r('rule', 4), 3)
toL(d.hl('g4'), d.hr('res'), 'x')
toL(d.hl('g8'), d.r('rule', 2), 'x', 'dash')
d.lab(30, 520, 'Read each line from the gap to the', 'n'); d.lab(30, 535, 'field it would change.', 'n')
d.lab(30, 570, 'The words these use that the rulebook', 'n'); d.lab(30, 585, 'does not name yet: armor_class, armored,', 'n')
d.lab(30, 600, 'seen, weapon, target_marked, target_hurt.', 'n')
d.lab(410, 200, 'a fixed number and', 'x'); d.lab(410, 215, 'a fixed string today', 'x')
S5 = d.out()

# ---------- 6. boundary cases ----------
d = Svg(1260, 630, "Six hard cases from levels 1 to 3 written as they would want to read: Hex, Armor of Agathys, Trip Attack, Mirror Image, Undead Fortitude and Pack Tactics. Red is what today's shape cannot say.")
d.band(10, 20, 1240, 590, 'b5', 'SIX THAT PUSH THE BOUNDARY', 'a class feature, three spells, two monster traits')
L, R, W = 30, 640, 590
d.box('hex', L, 70, W, 'spell: Hex (two conditions, one on each creature)', 'h4', [
    ('on caster', 'on damage, when the target is the hexed one', 'tx'),
    ('', 'do bonus 1d6', 'tv'),
    ('', 'the 1d6 is necrotic: a bonus has no damage type', 'tx'),
    ('on target', 'on check, when ability is the one chosen at the cast', 'tx'),
    ('', 'do mode toward disadvantage', 'tv'),
    ('ends', 'when the caster loses concentration', 'tx'),
    ('', "the target's half ends when the caster's does", 'tx'),
    ('moves', 'to a new target when this one drops to 0', 'tx')], 100)
d.box('aoa', L, 290, W, 'spell: Armor of Agathys (built and run)', 'h1', [
    ('resources', 'ward: max 5, start 5, when_empty end', 'tv'),
    ('', '5 for each spell slot level: a max that is worked out', 'tx'),
    ('effect 1', 'on damaged, drain ward by the damage taken', 'tv'),
    ('', 'nothing takes that much off the damage yet', 'tx'),
    ('effect 2', 'on damaged, when reach melee, need ward 1', 'tv'),
    ('', 'do damage 5 cold to attacker (nobody carries it out)', 'tv'),
    ('ends', 'when ward is empty', 'tv')], 100)
d.box('wolf', L, 490, W, 'monster: the wolf, Pack Tactics (fits today, written and run)', 'h1', [
    ('effect', 'on attack, when ally_beside_target yes', 'tv'),
    ('', 'do mode toward advantage', 'tv'),
    ('its bite', 'on a hit the target saves or falls prone: see Trip Attack', 'tx')], 100)
d.box('trip', R, 70, W, 'fighter 3: Battle Master, Trip Attack', 'h4', [
    ('resources', 'superiority dice: 4', 'tv'),
    ('', "the creature's, shared by every maneuver, back on a rest", 'tx'),
    ('effect', 'on damage, when weapon yes, cost dice: 1', 'tv'),
    ('', 'only if the holder chooses to', 'tx'),
    ('', 'do bonus 1d8', 'tv'),
    ('', 'do: the target saves, strength, against a worked-out DC', 'tx'),
    ('', 'on a failed save, give the target "prone"', 'tx')], 100)
d.box('mirror', R, 270, W, 'spell: Mirror Image', 'h4', [
    ('resources', 'images: max 3, start 3', 'tv'),
    ('effect', 'on attacked, needing an image but not paying', 'tx'),
    ('', 'roll a d20: 6, 8 or 11 to pass, by images left', 'tx'),
    ('', 'on a pass the attack aims at an image instead', 'tx'),
    ('', 'if that attack hits the image, cost images: 1', 'tx'),
    ('ends', 'when images is 0', 'tx')], 100)
d.box('zombie', R, 450, W, 'monster: the zombie, Undead Fortitude', 'h4', [
    ('effect', 'on dropped_to_zero (a new event name)', 'tv'),
    ('', 'when type is not radiant and critical no', 'tx'),
    ('', 'do: the holder saves, con, against 5 + the damage taken', 'tx'),
    ('', 'on a pass, it is at 1 hit point instead', 'tx')], 100)
S6 = d.out()

# ---------- 7. apply ----------
d = Svg(1260, 560, "Statuses that give statuses: the book's five entries, then six events fired at a table of three creatures.")
d.band(10, 20, 1240, 250, 'b3', 'THE BOOK: STATUSES BY NAME', 'apply_test.go')
d.box('b1', 30, 70, 370, "coward's buckler", 'h3', [('on', 'turn_start', 'tv'), ('do', 'apply "guard up" to holder', 'tv')], 50)
d.box('b2', 30, 170, 370, 'guard up', 'h3', [('on', 'armor_class: bonus +2', 'tv'), ('on', 'attack: drain guard 1', 'tv'), ('ends', 'when guard is empty', 'tv')], 50)
d.box('b3', 440, 70, 370, "wolf's bite", 'h3', [('on', 'damage', 'tv'), ('do', 'apply "prone" to target', 'tv')], 50)
d.box('b4', 440, 170, 370, 'prone', 'h3', [('on', 'attacked, melee: advantage', 'tv'), ('on', 'stood_up: drain down, all', 'tv'), ('ends', 'when down is empty', 'tv')], 50)
d.box('b5', 850, 70, 380, 'rusty blade', 'h3', [('on', 'damage', 'tv'), ('do', 'apply "bleeding" to target', 'tv')], 50)
d.box('b6', 850, 170, 380, 'bleeding', 'h3', [('again', 'stack', 'tv'), ('on', 'turn_start: 1 slashing to holder', 'tv')], 50)
d.band(10, 290, 1240, 250, 'b5', 'THE TABLE: WHO HOLDS WHAT, AND CARRYING OUT EACH APPLY', 'Example_apply: 30 lines of test code', )
d.box('s1', 30, 340, 370, "squire's turn starts", 'h4', [('holds', 'buckler, guard up', 'tv'), ('armor', '+2', 'tv')], 60)
d.box('s2', 440, 340, 370, 'given again while held', 'h4', [('holds', 'buckler, guard up', 'tv'), ('armor', '+2: replaced, not +4', 'tv')], 60)
d.box('s3', 850, 340, 380, 'squire attacks', 'h4', [('holds', 'buckler', 'tv'), ('armor', '+0: guard up ended', 'tv')], 60)
d.box('s4', 30, 440, 370, 'the wolf bites the squire', 'h4', [('holds', 'buckler, prone', 'tv'), ('next', 'melee attack on it: advantage', 'tv')], 60)
d.box('s5', 440, 440, 370, "squire's next turn, then stands", 'h4', [('holds', 'buckler, guard up', 'tv'), ('armor', '+2 again; prone gone', 'tv')], 60)
d.box('s6', 850, 440, 380, 'the bandit cuts the wolf twice', 'h4', [('holds', 'bite, bleeding, bleeding', 'tv'), ('turn', '1 slashing, twice', 'tv')], 60)
for a, b in (('s1', 's2'), ('s2', 's3'), ('s4', 's5'), ('s5', 's6')):
    d.curve(d.hr(a), d.hl(b), 1)
S7 = d.out()

# ---------- 8. concentration ----------
d = Svg(1260, 570, "Concentration: a spell gives its statuses and concentrating under one link, and concentrating's ending ends them all.")
d.band(10, 20, 1240, 270, 'b3', 'THE BOOK', 'concentration_test.go')
d.box('c1', 30, 70, 590, 'bless (the spell, on the caster for one casting)', 'h3', [('on', 'cast', 'tv'), ('do', 'apply "blessed" to targets, link $link', 'tv'), ('do', 'apply "concentrating" to holder, link $link', 'tv')], 50)
d.box('c2', 30, 190, 590, 'blessed', 'h3', [('on', 'attack, save: bonus 1d4', 'tv'), ('link', 'bless#1, set when it is applied', 'tv')], 50)
d.box('c3', 640, 70, 590, 'concentrating', 'h3', [('again', 'replace: only one at a time', 'tv'), ('on', 'damaged: ask a con save, DC 10', 'tv'), ('on', 'save_result, failed: drain focus, all', 'tv'), ('ends', 'when focus is empty', 'tv'), ('on', 'ends: end link $link on everyone', 'tv')], 60)
x, y = d.bot('c1', 60); d.path((x, y), 'V183', (x, 190), 'd', 3)
d.curve(d.r('c1', 2), d.hl('c3'), 3)
d.band(10, 310, 1240, 240, 'b5', 'THE TABLE', 'Example_concentration')
d.box('k1', 30, 360, 280, 'bless is cast', 'h4', [('cleric', 'concentrating', 'tv'), ('fighter', 'blessed', 'tv'), ('rogue', 'blessed', 'tv'), ('ogre', 'nothing', 'tm')], 70)
d.box('k2', 340, 360, 280, 'cleric hit, save passed', 'h4', [('cleric', 'concentrating', 'tv'), ('fighter', 'blessed', 'tv'), ('rogue', 'blessed', 'tv'), ('ogre', 'nothing', 'tm')], 70)
d.box('k3', 650, 360, 280, 'cleric hit, save failed', 'h4', [('cleric', 'nothing', 'tm'), ('fighter', 'nothing', 'tm'), ('rogue', 'nothing', 'tm'), ('ogre', 'nothing', 'tm')], 70)
d.box('k4', 960, 360, 270, 'bless again, then hex', 'h4', [('cleric', 'concentrating', 'tv'), ('fighter', 'nothing', 'tm'), ('rogue', 'nothing', 'tm'), ('ogre', 'hexed', 'tv')], 70)
for a, b in (('k1', 'k2'), ('k2', 'k3'), ('k3', 'k4')):
    d.curve(d.hr(a), d.hl(b), 1)
d.lab(650, 510, 'Its ending ends its link.', 'n')
d.lab(960, 510, 'Hex replaced the first concentrating.', 'n'); d.lab(960, 525, 'Being replaced is an ending, so the', 'n'); d.lab(960, 540, 'blesses went. No rule was written for it.', 'n')
S8 = d.out()

# ---------- 9. saves ----------
d = Svg(1260, 560, "A save is a step: one effect asks, the saver's statuses change the roll, and the result comes back to the asker as an event.")
d.band(10, 20, 1240, 250, 'b3', 'ONE SAVE, THREE STATUSES THAT DO NOT KNOW EACH OTHER', 'saves_test.go')
d.box('v1', 30, 70, 380, "burning hands (on the wizard)", 'h3', [('on', 'cast', 'tv'), ('do', 'ask a dex save, DC 13, for "burning hands"', 'tv'), ('on', 'save_result, failed: $full fire to saver', 'tv'), ('on', 'save_result, passed: $half fire to saver', 'tv')], 40)
d.box('v2', 450, 70, 360, 'the table carries the save out', 'h4', [('asks', "the saver's statuses: on save", 'tv'), ('gets', 'mode, bonus, auto-fail', 'tv'), ('rolls', 'a d20, or two', 'tv'), ('fires', 'save_result back at the asker', 'tv')], 64)
d.box('v3', 850, 70, 380, 'danger sense (on the barbarian)', 'h3', [('on', 'save, when ability dex', 'tv'), ('do', 'mode toward advantage', 'tv')], 40)
d.box('v4', 850, 170, 380, 'paralyzed (on the ghoul)', 'h3', [('on', 'save, when ability str or dex', 'tv'), ('do', 'auto-fail', 'tv')], 40)
d.curve(d.r('v1', 1), d.hl('v2'), 3)
d.curve(d.r('v2', 0), d.hl('v3'), 1)
d.curve(d.r('v2', 0), d.hl('v4'), 1)
d.band(10, 290, 1240, 250, 'b5', 'THE TABLE', 'Example_saves')
d.box('w1', 30, 340, 380, 'the wolf bites: str save, DC 11', 'h4', [('squire', '8: failed, prone', 'tv'), ('knight', '15: passed, nothing', 'tv')], 80)
d.box('w2', 450, 340, 360, 'burning hands: dex save, DC 13', 'h4', [('goblin', '5: failed, 6 fire', 'tv'), ('barbarian', 'advantage, 16: passed, 3 fire', 'tv'), ('ghoul', '19: failed anyway, 6 fire', 'tv')], 90)
d.box('w3', 850, 340, 380, 'the cleric is hit, twice: con save, DC 10', 'h4', [('first', '12: passed, bless stays', 'tv'), ('second', '3: failed, bless ends on the fighter', 'tv')], 80)
d.lab(30, 470, 'Typed into the data, not worked out:', 'x'); d.lab(30, 485, 'the DC; "half" as a number the caster gives.', 'x')
d.lab(450, 490, 'Not rolled: bonus dice on a save', 'x'); d.lab(450, 505, "(bless's 1d4). No ability modifier.", 'x')
d.lab(850, 470, 'The table is 81 lines of test code and', 'x'); d.lab(850, 485, 'now holds a real 5e rule: how a save', 'x'); d.lab(850, 500, 'is resolved.', 'x')
S9 = d.out()

# ---------- A. the pieces ----------
d = Svg(1260, 800, "The pieces: the caller and the outside at the top, the resolution and status packages in the rulebook, and the two leaves beneath.")
d.band(10, 20, 1240, 170, 'b5', 'OUTSIDE: WHAT A GAME SERVER BRINGS', 'not in the prototype; the examples stand in for it')
d.band(10, 210, 1240, 370, 'b3', 'THE RULEBOOK', 'resolution, 656 lines; status, 501')
d.band(10, 600, 1240, 180, 'b1', 'THE LEAVES', 'packages mechanics (366 lines) and resources (98): no 5e word in either')
d.box('caller', 30, 70, 380, 'the caller', 'h4', [('asks for', 'a strike, a cast, or a happening', 'tv'), ('names', 'who is the target, who sees it', 'tv'), ('gives', "each creature's sheet", 'tv'), ('keeps', 'a pause, until its answer comes', 'tv')], 80)
d.box('outside', 850, 70, 380, 'Outside', 'h4', [('Roll()', 'the next d20', 'tv'), ('Choose(who, offer)', 'yes, no, or not yet', 'tv'), ('', 'the whole seam: two methods', 'tm')], 160)
d.box('table', 440, 260, 380, 'resolution.Table', 'h3', [('Book', 'where statuses come from', 't3'), ('Holds', 'who holds what, in this fight', 't1'), ('Sheets', 'armor class, weapon, damage', 'tv'), ('Strike(…)', 'an attack', 'tv'), ('Cast(…)', 'a spell', 'tv'), ('Happen(…)', 'anything else: a turn starts', 'tv'), ('Resume(pause, yes)', 'go on after an answer', 'tv')], 150)
d.box('run', 440, 450, 380, 'how every call runs', 'h3', [('1', 'on a copy of what everyone holds', 'tv'), ('2', 'the door pays: the cost, or nothing', 'tv'), ('3', 'everyone in it is asked together', 'tv'), ('4', 'steps are carried out; results fire back', 'tv'), ('5', 'kept only if it finishes', 'tv')], 40)
d.box('book', 30, 260, 380, 'status.Book', 'h3', [('is', 'name → a status as written', 'tv'), ('', 'data, with "$holes"', 'tm'), ('Give(name, params)', 'one status, holes filled', 'tv'), ('Compile()', 'checks the whole book', 'tv'), ('Load(saved)', 'a held status, back', 'tv')], 160)
d.box('kinds', 850, 260, 380, 'kinds: what an effect can do', 'h3', [('answers', 'mode, bonus, resistance, immunity,', 'tv'), ('', 'vulnerability, auto_fail, become, reroll', 'tv'), ('steps', 'apply, end, save, roll, offer,', 'tv'), ('', 'strike, damage, cancel', 'tv'), ('nobody yet', 'move, show', 'tx')], 100)
d.box('hap', 850, 420, 380, 'what comes back, as values', 'h3', [('Tested', 'who rolled what against what', 'tv'), ('Hurt, Dealt', 'who takes how much', 'tv'), ('Offered', 'who was asked, and said', 'tv'), ('Stopped', 'what was cancelled', 'tv'), ('or a Pause', 'plain data: the call, dice, answers', 'tv'), ('or an error', 'cannot pay, a loop, no target', 'tx')], 100)
d.box('chk', 30, 420, 380, 'checked before anything runs', 'h3', [('one status', 'an unknown word, kind or resource', 'tv'), ('one given', 'a hole left empty', 'tv'), ('the book', 'a name that is not there, an', 'tv'), ('', 'offer or save nobody answers', 'tv')], 90)
d.box('mech', 30, 650, 790, 'mechanics', 'h1', [('Held', 'what one creature holds: Fire(event), Give, End, Pay(cost)', 'tv'), ('Status', 'resources, effects, ends, again, and what it remembers (marks)', 'tv'), ('Effect', 'on, when, from, drain, fill, once_per, do', 'tv'), ('knows', 'no 5e word; never looks inside a do', 'tm')], 80)
d.box('resb', 850, 650, 380, 'resources', 'h1', [('Pool', 'name → max, have', 'tv'), ('Amount', 'a number, "all", or a named number', 'tv'), ('Short', 'the error when there is not enough', 'tv')], 80)
x, y = d.bot('caller', 300); d.path((x, y), 'V226 H560 V253', (560, 260), 'd', 'n')
d.lab(340, 222, 'Strike, Cast, Happen, Resume', 'n')
a = d.l('table', 0); d.path(a, 'H424', (417, a[1]), 'l', 3)
x, y = d.top('table', 320); d.path((x, y), 'V140 H843', (850, 140), 'r', 'n')
d.lab(770, 134, 'asks', 'n')
x, y = d.bot('run', 80); d.path((x, y), 'V643', (x, 650), 'd', 1)
d.lab(530, 625, 'Held.Fire, Give, End, Pay', 1)
a = d.hr('mech'); d.path(a, 'H843', (850, a[1]), 'r', 1)
SA = d.out()

# ---------- B. a round ----------
d = Svg(1260, 720, "One round for four creatures, beat by beat: what is fired, which statuses answer, what the table carries out, and what everyone holds afterwards.")
d.band(10, 20, 1240, 680, 'b4', 'ONE ROUND, AND A BIT', 'Example_round: one book of six statuses, four creatures, every event through the Table')
def beat(id, x, y, title, rows): d.box(id, x, y, 390, title, 'h4', rows, 124)
beat('b0', 30, 70, 'before', [('cleric', 'bless (the spell)', 'tv'), ('rogue', 'sneak attack', 'tv'), ('fighter', 'battle master: 1 die', 'tv'), ('ogre', 'nothing', 'tm')])
beat('b1', 435, 70, '1. the cleric casts bless', [('fired', 'cast, at the cleric', 't3'), ('bless does', 'apply blessed to the targets', 'tv'), ('', 'apply concentrating to the holder', 'tv'), ('Table', 'gives all three, under link bless#1', 't1'), ('now', 'rogue and fighter: blessed', 'tv')])
beat('b2', 840, 70, '2. the rogue attacks the ogre', [('fired', 'attack, at the rogue', 't3'), ('blessed', 'bonus 1d4', 'tv'), ('rolled', '14 against 11: a hit', 'tv'), ('fired', 'damage, at the rogue', 't3'), ('sneak attack', 'once per turn: bonus 1d6', 'tv')])
beat('b3', 30, 270, '3. the fighter attacks the ogre', [('fired', 'attack, then damage', 't3'), ('battle master', 'offer: trip attack, for 1 die', 'tv'), ('Table', 'asks Outside: yes; fires choice', 't1'), ('Table', 'takes the die: the offer was its cost', 't1'), ('battle master', '1d8; asks a save', 'tv'), ('Table', 'ogre rolls 6 against 13: failed', 't1'), ('', 'fires save_result back', 't1'), ('battle master', 'apply prone to the saver', 'tv'), ('now', 'ogre: prone', 'tv')])
beat('b4', 435, 270, '4. the ogre attacks the cleric', [('fired', 'attack, at the ogre', 't3'), ('prone', 'mode: disadvantage', 'tv'), ('rolled', '17 and 16, takes 16: a hit', 'tv'), ('fired', 'damaged, at the cleric', 't3'), ('concentrating', 'asks a con save', 'tv'), ('Table', 'cleric rolls 4 against 10: failed', 't1'), ('concentrating', 'ends on a failed save', 'tv'), ('its last word', 'end link bless#1, on everyone', 'tv'), ('now', 'nobody is blessed', 'tx')])
beat('b5', 840, 270, '5. the rogue attacks again', [('fired', 'turn_start, at the rogue', 't3'), ('sneak attack', 'its once per turn is new', 'tv'), ('fired', 'attacked, at the ogre', 't3'), ('prone', 'mode: advantage', 'tv'), ('rolled', '3 and 12, takes 12: a hit', 'tv'), ('blessed', 'gone: no 1d4', 'tx'), ('sneak attack', 'bonus 1d6, again', 'tv')])
d.curve(d.hr('b0'), d.hl('b1'), 'n'); d.curve(d.hr('b1'), d.hl('b2'), 'n'); d.curve(d.hr('b3'), d.hl('b4'), 'n'); d.curve(d.hr('b4'), d.hl('b5'), 'n')
d.box('b6', 30, 540, 795, 'the attack is one call: resolution.Strike', 'h1', [('1', 'attacker and target are asked together; one d20 test of their answers', 'tv'), ('2', 'on a hit the target hears "hit": where shield, mirror image go', 'tv'), ('3', 'the attacker is asked what it adds; then the target hears "damaged"', 'tv')], 40)
d.lab(850, 560, 'Violet: an event. Teal: the Table', 'n'); d.lab(850, 575, 'acting. Plain: a status answering.', 'n')
SB = d.out()

# ---------- C. the words ----------
d = Svg(1260, 500, "The words a status is written in: its own fields, an effect's fields, what a when can read, and the two ways to spend and to end.")
d.band(10, 20, 1240, 220, 'b1', 'WHAT A STATUS IS WRITTEN IN', 'as of 23 December')
d.box('w1', 30, 70, 380, 'a status', 'h1', [('resources', 'pools: a name, a max, a start', 'tv'), ('effects', 'what it does, below', 'tv'), ('ends', 'how it ends by itself', 'tv'), ('ends_when_empty', 'a pool that ends it at nothing', 'tv'), ('again', 'replace, stack, or overlap', 'tv')], 130)
d.box('w2', 440, 70, 380, 'an effect', 'h1', [('on', 'the events it listens for', 'tv'), ('when', 'the facts that must hold', 'tv'), ('from', "another status's pool, not its own", 'tv'), ('drain, fill', 'what it spends and gains', 'tv'), ('once_per', 'at most once until this event', 'tv'), ('do', 'kinds: answers and steps', 'tv')], 100)
d.box('w3', 850, 70, 380, 'a when can read', 'h1', [('a fact', '"reach": ["melee"]', 'tv'), ('a pool', '"dice": ["some"] or ["empty"]', 'tv'), ('a count', '"images": ["3"], "levels": ["3+"]', 'tv'), ('as', 'things were when the event arrived', 'tm'), ('a missing fact', 'is missing: the effect says "depends"', 'tv')], 80)
d.band(10, 260, 1240, 220, 'b3', 'TWO PAIRS THAT SETTLED', '')
d.box('p1', 30, 310, 380, 'a pool, or something remembered', 'h3', [('pool', 'a quantity you have and spend:', 'tv'), ('', 'dice, slots, a ward, an action', 'tv'), ('remembered', 'once_per, and ends … unless:', 'tv'), ('', 'sneak attack, rage, dodging', 'tv'), ('was', 'pools of 1 standing in for memory', 'tm')], 100)
d.box('p2', 440, 310, 380, 'spent by an effect, or at the door', 'h3', [('drain', 'nobody chose: a ward soaks damage', 'tv'), ('a cost', 'someone chose: an attack, a spell,', 'tv'), ('', 'a yes to an offer', 'tv'), ('a cost is', 'status → resource → amount,', 'tv'), ('', 'all of it or none of it', 'tv')], 80)
d.box('p3', 850, 310, 380, 'a turn is a status', 'h3', [('holds', 'an action, a reaction', 'tv'), ('fills', 'at turn start', 'tv'), ('shield costs', 'turn: reaction 1', 'tv'), ('', 'and spell slots: slots 1', 'tv'), ('so', 'nobody is asked what they cannot pay', 'tv')], 112)
SC = d.out()

# ---------- D. five wild spells ----------
d = Svg(1260, 600, "Five spells picked to break the shape, what each needed that was not there, and how each is written.")
d.band(10, 20, 1240, 560, 'b4', 'FIVE SPELLS PICKED TO BREAK IT', 'three new kinds; neither leaf changed')
def sp(id, x, y, title, rows, col=70): d.box(id, x, y, 390, title, 'h4', rows, col)
sp('s1', 30, 70, 'counterspell', [('needed', 'to stop a spell as it is cast', 'tx'), ('on', 'cast_seen', 't3'), ('do', 'offer: a reaction and a slot', 'tv'), ('on', 'choice: yes', 't3'), ('do', 'cancel', 't1'), ('new', 'kind cancel; a cast you can react to', 'tv')])
sp('s2', 435, 70, 'sanctuary', [('needed', 'the attacker loses the attack', 'tx'), ('on', 'attacked', 't3'), ('do', 'save: the attacker, wis 13', 'tv'), ('on', 'save_result: failed', 't3'), ('do', 'cancel, before the die', 't1'), ('ends', 'on its holder attacking', 'tv')])
sp('s3', 840, 70, 'mirror image', [('needed', 'a bare d20, by how many are left', 'tx'), ('on', 'hit, when images is 3', 't3'), ('do', 'roll against 6 (2: 8, 1: 11)', 't1'), ('on', 'roll_result: passed', 't3'), ('drain', 'images 1', 'tv'), ('do', 'cancel the hit', 't1'), ('new', 'kind roll; a when on a count', 'tv')])
sp('s4', 30, 290, 'warding bond', [('needed', 'its giver takes the same damage', 'tx'), ('on', 'armor_class', 't3'), ('do', 'bonus 1', 'tv'), ('on', 'damaged', 't3'), ('do', 'resistance', 'tv'), ('do', 'damage: amount from the event,', 't1'), ('', 'to "$giver"', 't1'), ('new', 'a status can name who gave it', 'tv')])
sp('s5', 435, 290, 'wild shape', [('needed', "another creature's body", 'tx'), ('pool', 'hide 11; ends when empty', 'tv'), ('on', 'sheet', 't3'), ('do', 'become: armor 13, bite 7', 't1'), ('on', 'damaged', 't3'), ('drain', 'hide, by the damage', 'tv'), ('new', 'kind become, an answer', 'tv')])
d.box('s6', 840, 290, 390, 'what still bends', 'h9', [('wild shape', 'leftover damage is lost', 'tx'), ('roll, save', 'nearly one kind', 'tx'), ('two forms', 'the last one wins, silently', 'tx'), ('picked by', 'the session, not by Kirk', 'tx')], 90)
d.lab(30, 520, 'Violet: an event it listens for. Teal: a kind or a field that was new for this spell. All five are in one book, and Compile finds nothing wrong with it.', 'n')
SD = d.out()

# ---------- E. what the real toolkit asked for ----------
d = Svg(1260, 700, "Eight things the real toolkit does that the prototype lacked on the morning of 23 December, and how each was answered by that evening.")
d.band(10, 20, 1240, 660, 'b3', 'WHAT THE REAL CODE DOES THAT WE DID NOT', 'found by reading it, 23 December; answered the same day')
def gp(id, x, y, title, rows, col=70): d.box(id, x, y, 390, title, 'h3', rows, col)
gp('g1', 30, 70, 'asking without doing', [('was', 'an effect fired, or silently did not', 'tx'), ('now', 'applies, does not apply, or depends,', 'tv'), ('', 'each with a reason and words', 'tv'), ('how', 'the walk that fires also records', 't1'), ('', 'what each effect said', 't1'), ('so', 'asking and doing cannot disagree', 'tv')])
gp('g2', 435, 70, 'amounts read live', [('was', 'a hole, filled once when given', 'tx'), ('now', '"amount_from": "con_mod"', 't1'), ('', '"by": rogue_level, 1: 1d6, 3: 2d6', 't1'), ('read', 'from the holder, each time it fires', 'tv'), ('so', 'a level gained shows at once', 'tv'), ('leaf', 'unchanged', 'tm')])
gp('g3', 840, 70, 'only one counts', [('was', 'two blessings gave 2d4', 'tx'), ('now', '"again": "overlap"', 't1'), ('', 'both held; the first given counts', 'tv'), ('then', 'when it ends, the next takes over', 'tv'), ('ruled', 'the oldest blessing applies', 'tv')])
gp('g4', 30, 280, 'hearing about others', [('was', 'a status heard only its holder', 'tx'), ('now', 'other_turn_end, with "whose"', 't3'), ('', 'given, with "status" and "giver"', 't3'), ('so', 'guiding bolt lasts to the caster\'s turn', 'tv'), ('', 'an antidote ends poisoned', 'tv'), ('', 'immune refuses a second sanctuary', 'tv'), ('leaf', 'unchanged; no new kind', 'tm')])
gp('g5', 435, 280, 'the last one leaves', [('was', 'a link only ended outward', 'tx'), ('now', 'link_ended, with how many are left', 't3'), ('so', 'heroism on two ends for the bard', 'tv'), ('', 'when the second one runs out', 'tv'), ('and', 'every ending has a reason:', 'tv'), ('', 'emptied, rule, ended, replaced', 't1')])
gp('g6', 840, 280, 'the game you started', [('was', 'a saved status followed the library', 'tx'), ('now', 'a game is saved with its book', 't1'), ('so', 'an edit or a removal reaches only', 'tv'), ('', 'games started afterwards', 'tv'), ('ruled', 'the game you started is the', 'tv'), ('', 'game you play', 'tv')])
gp('g7', 30, 510, 'a missing fact', [('was', 'missing meant no', 'tx'), ('now', 'missing is missing: "depends"', 'tv'), ('asking', 'shows it, with the fact named', 'tv'), ('doing', 'is refused, naming the status', 'tv')])
gp('g8', 435, 510, 'damage, as taken', [('was', 'resistance was said, never applied', 'tx'), ('now', 'the target is asked, then told', 'tv'), ('kinds', 'immunity, vulnerability, reroll', 't1'), ('a save', 'DC from the damage: 10, or half', 't1')])
d.box('g9', 840, 510, 390, 'left for the design', 'h9', [('seen', 'what an observer knows, not the truth', 'tx'), ('time', 'outside a fight', 'tx'), ('shown', 'a display name and detail', 'tx'), ('books', "the rulebook's and an author's", 'tx'), ('names', 'dnd5e/status already exists', 'tx')], 70)
SE = d.out()

CSS = open('style.css').read()
page = f'''<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Effects prototype layers</title>
<meta name="claude:search" content="Four drawings of a Go prototype for rulebook conditions. Every box is a real type with its real fields and every line is a relationship: the leaf's rule and resource shapes, sneak attack and rage filled in with an example going through each, and one attack passing through two creatures. Teal, violet and slate bands on a pale ground, with red for what does not exist.">
<link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=Inter:wght@400;500;600&family=Space+Grotesk:wght@500;600&family=JetBrains+Mono:wght@400;500;600&display=swap">
<style>
{CSS}
</style>
</head>
<body>
<main>
<header>
  <h1>Effects prototype: the shapes, and things going through them</h1>
  <p class="stamp">Drawings, not a document. Every box is a real type with its real fields, read from branch <span class="tn">prototype/effects</span> on 23 December 2026. The five start-here drawings are the newest; 1 to 9 below them are older and show how each part was reached. Every line is a relationship. Scroll sideways on a narrow screen.</p>
</header>

<section>
  <h2>Start here: the four pieces</h2>
  {SA}
  {key([('', '<strong>A book</strong> is the rulebook\'s statuses as written data: a name, and what the status says. Nobody holds anything yet. Prone, blessed and sneak attack are entries in a book.'),
        ('', '<strong>The table</strong> is one fight: who holds what. You ask it for a strike, a cast or some other happening; it asks everyone involved what their statuses do, and carries that out, which may make more things happen.'),
        ('', '<strong>Outside</strong> is all the table needs from a game: a die, and someone to ask. If the answer is not ready, the call stops with a pause, and nothing is changed until it is resumed.'),
        ('', '<strong>The leaves</strong> know no 5e. <span class="tn">mechanics</span> fires an event at what one creature holds; <span class="tn">resources</span> is a pool that can be drained and filled.'),
        ('', '<strong>An answer</strong> (mode, bonus) is handed back for the caller to combine. <strong>A step</strong> (apply, save, offer) makes something else happen, and its result comes back as a new event.')])}
</section>

<section>
  <h2>Start here: one round, beat by beat</h2>
  {SB}
  <p><strong>Read each box top to bottom.</strong> An event is fired; a status answers; where the answer is a step, the table carries it out and fires the result back. Beat 4 is the longest chain: a hit, a save, an ending, and that ending\'s last word reaching two other creatures.</p>
</section>

<section>
  <h2>Start here: the words a status is written in</h2>
  {SC}
</section>

<section>
  <h2>Start here: what the real toolkit asked for</h2>
  {SE}
  <p><strong>Sizes now:</strong> resources 98 lines, mechanics 366, status 501 with 71 for the words and 154 for compile, resolution 656; 37 running examples. The real code doing the same jobs is about 9,200 lines. The prototype is now the bench for three sessions writing the whole book as data (rpg-project #1926, #1927, #1928); what is left is design and build.</p>
</section>

<section>
  <h2>Start here: five spells picked to break it</h2>
  {SD}
  <p><strong>The bar was:</strong> find something that needs a new kind, and see whether it fits. Three new kinds went in. Adding one is a type, a line in the kinds table, and a few lines in resolution to carry it out.</p>
</section>

<section>
  <h2>1. The shapes: a status is its resources and its effects</h2>
  {S1}
  {key([('', '<span class="tn c1">teal</span>: a type the leaf owns. <span class="tn c3">violet</span>: a type or word the rulebook brings.'),
        ('s1', 'A field holds that shape. Read it from the dot to the arrow.'),
        ('s2x', 'A joint between layers: the effect carries the rulebook\'s kinds without reading them.'),
        ('s3', 'The rulebook plugs its own words into the leaf.'),
        ('sn', 'A name that points at another shape, or one shape checked against another.'),
        ('1', 'Resistance and auto-fail have no fields and no combine rule. Vulnerability, immunity and auto-succeed are untried.'),
        ('2', '<span class="tn">Dice</span> is a bare string. The toolkit has a dice type.'),
        ('3', 'An event or fact name the rulebook does not have is refused when a status is read. Values are not checked.')])}
  <p><strong>An effect reads:</strong> on these events, when these facts hold, drain and fill these resources, do these things.</p>
</section>

<section>
  <h2>2. An example going through it: sneak attack, once per turn</h2>
  {S2}
  {key([('s4', 'What happens next in play, left to right.'),
        ('1', 'Four sets for one effect. "Finesse or ranged" and "advantage, or an enemy beside and no disadvantage" multiply out, because "or" is only allowed between sets.'),
        ('2', '<span class="tn">mode</span> is the one fact that comes from other effects: it is the answer to the attack roll, carried here. See drawing 4.'),
        ('3', 'Nobody builds <span class="tn">enemy_beside_target</span>. The test types it in. It needs positions and who is hostile to the target.')])}
</section>

<section>
  <h2>3. Another one: rage, and what keeps it going</h2>
  {S3}
  {key([('s4', 'What happens next in play, left to right.'),
        ('', 'Effects pay in the order listed, each from what the ones before left.'),
        ('', 'Not here: rage\'s uses per long rest. They are spent to get the condition, so they belong to the creature.')])}
</section>

<section>
  <h2>4. One attack going through two creatures</h2>
  {S4}
  {key([('s4', 'What happens next in play.'),
        ('1', 'Carried by hand in the test today. Nothing in either package moves an answer onto the next event.'),
        ('2', 'Typed in by the test, as in drawing 2.')])}
  <p><strong>What is still open.</strong> Who builds an event's facts. The four sets. Bonuses always stack: two blesses give 2d4. And everything red in drawing 5.</p>
</section>

<section>
  <h2>5. A wider set: what fits, and what each misfit would change</h2>
  {S5}
  {key([('', '<span class="tn cx">red title</span>: the shape lacks it. <span class="tn c3">violet title</span>: a new kind, and the shape holds. <span class="tn c4">slate title</span>: outside what a condition is.'),
        ('1', 'Fits if somebody supplies a fact about the target: that it is marked, that it is hurt.'),
        ('2', 'Works only because asking spends nothing. See "need, not pay".'),
        ('3', 'Said as a cost that can never be paid, with else end.'),
        ('4', 'It applies once, and then the spent mark is still held.')])}
  <p><strong>The count.</strong> Fifteen written and run in today's shape, two of them awkward. About thirty read against it. The gap most of them share is the amount: a number worked out from the level, an ability, proficiency, a resource or a spell slot.</p>
</section>

<section>
  <h2>6. Pushing the boundary: six hard ones, as they would want to read</h2>
  {S6}
  {key([('', '<span class="tn cx">red</span>: today\'s shape cannot say this line. Black: it can.'),
        ('', '<strong>A do aimed at someone else.</strong> Damage back at the attacker; a condition given to the target.'),
        ('', '<strong>Asking a save as a do</strong>, with what follows a pass or a fail.'),
        ('', '<strong>A number taken from the event.</strong> The damage taken becomes a cost, or part of a DC.'),
        ('', '<strong>Replacing what happened.</strong> At 1 hit point instead; aimed at an image instead.'),
        ('', '<strong>Two conditions tied together</strong>, one on each creature.'),
        ('', '<strong>A roll inside an effect.</strong>')])}
  <p><strong>Since this drawing:</strong> Armor of Agathys runs, and so does Pack Tactics. The wolf's bite gives prone, without its save. See drawing 7.</p>
  <p><strong>Read across them.</strong> Sneak attack was hard in its <span class="tn">when</span>. None of these is: every hard line is in the <span class="tn">do</span>, or in what an effect may spend.</p>
</section>

<section>
  <h2>7. Statuses that give statuses</h2>
  {S7}
  {key([('', 'An item is one status that lasts. What it grants is another that comes and goes.'),
        ('', '<span class="tn">again</span> is the status\'s own choice: replace unless it says stack. Replacing also refreshes.'),
        ('', '<span class="tn cx">Not there:</span> a save before the apply; params for the applied status; who "target" is comes from a map the test types in.'),
        ('', '<span class="tn cx">Still test code:</span> the table. It is the first thing with creatures in it.')])}
</section>

<section>
  <h2>8. Concentration: a link, and an ending</h2>
  {S8}
  {key([('', 'A status does something as it ends by listening for it: an effect on <span class="tn">ends</span>.'),
        ('', 'A <span class="tn">link</span> ties together what one casting gave. The leaf carries it and never reads it.'),
        ('', '<span class="tn cx">Typed in by the test:</span> the link\'s value, and the casting itself.'),
        ('', '<span class="tn cx">To check:</span> a frenzy given again while one is held now leaves exhaustion, because the first one ended.')])}
</section>

<section>
  <h2>9. Saves that change things</h2>
  {S9}
  {key([('', 'One effect asks. The result comes back as an event, and another effect of the same status goes on from it with an ordinary <span class="tn">when</span>.'),
        ('', 'The saver\'s own statuses change the roll. The asker\'s status reads the result. Neither knows the other.'),
        ('', 'This is the pattern <span class="tn">mode</span> was the first case of: a step\'s result becomes something the next step reads.'),
        ('', 'Nothing was added to either leaf.')])}
</section>

</main>
</body>
</html>
'''
open(sys.argv[1], 'w').write(page)
