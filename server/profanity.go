package main

import (
	"regexp"
	"strings"
	"unicode"
)

// Egyszerű trágárságszűrő (magyar és angol) a csevegéshez, a szobák nevéhez és a játékosnevekhez.
// Szavanként vizsgál: a szót kisbetűsítve, a "leet" írást (0->o, 1->i, 3->e, 4->a, 5->s, 7->t, @->a,
// $->s) és a hasonló kinézetű (cirill, teljes szélességű) betűket feloldva, az ismételt betűket
// ("fuuuck") elfogadva. A tiltott szót az első betűje után csillagokra cseréli. Csak a szokásos
// eseteket fogja meg (szóközökkel, pontokkal széthúzott szavakat nem), és kerüli az ártatlan szavakat.

// badWord: re a tiltott, ok (ha van) az ártatlan szavak mintája, mindkettő az egész szóra vagy a
// részére (^, $). A mintákban egy kisbetűs magánhangzó az ékezeteseket is jelenti, a nagybetűs csak az
// ékezet nélkülit: "szAr" nem illik a szár, "fOs" a fős, "bAsz" a kolbász és a szabász szóra.
type badWord struct{ re, ok *regexp.Regexp }

// az igekötők (és ami még elé kerülhet)
const verbPrefix = `(meg|ki|be|fel|le|el|at|ossze|ra|agyon|szet|oda|ide|vissza|bele|hozza|neki|vegig|felre|anya|anyad|kutya)?`

var badWords = compileBad([][2]string{
	// magyar
	{`kurva`, `kurvatur`},
	{`kurwa`, ``},
	{`geci`, `regeci|geci(kk|klus|lin)`},
	{`picsA|picsa(j|k|t|n|v|r|b)`, ``},
	// a "fa sz..." és "...fa sz..." összetételek (faszén, hárfaszóló) miatt csak a szokásos folytatásokkal
	{`fAsz(t|a|at|ak|ad|om.*|od.*|ok.*|on|nak|ba|ban|bol|ra|rol|sag.*|fej.*|kalap.*|szop.*|opo.*|kivan.*|ari|agyerek.*|asag.*|ul|u|i|ert|ig|al)?$`, `puffAszt`},
	{`^` + verbPrefix + `bAsz`, `^bAszk(ok.*|ot|nak|kal|ul|fold.*|ir.*|bar.*|ell.*|gyu.*)?$|^bAsz(us|ist|git|bar|kul|kla|hang)|^raba(sz)(en|ab)`},
	{`^` + verbPrefix + `bAzd`, ``},
	{`bAzmeg`, ``},
	{`^buzi`, `^buzi(as|ta|nka)`},
	{`kocsog`, `(tejes|mezes|cserep)kocsog|kocsog(duda|kalap)`},
	{`csicska`, ``},
	{`ribanc`, ``},
	{`^segg`, ``},
	{`^szAr(t|ok|os|osak|ul|ni|ba|sag.*|hazi.*)?$`, ``},
	{`^fOs(t|ok|os|ol)?$`, ``},
	{`^pina(k|t|ja)?$`, ``},
	{`^punci(k|t|ja)?$`, ``},
	{`^nyomorek(ok|ot)?$`, ``},
	// angol
	{`fuck`, ``},
	{`^fuk$`, ``},
	{`^(bull|horse|chicken|dip|dog)?shit(s|y|ed|er|ing|head.*|load.*|face.*|hole.*|show)?$`, ``},
	{`bitch`, ``},
	{`^cunt`, ``},
	{`asshole`, ``},
	{`motherf`, ``},
	{`^nigger`, ``},
	{`^nigga`, `^niggard`},
	{`faggot`, ``},
	{`^fAg$`, ``},
	{`^dick(s|head.*)?$`, ``},
	{`^cocks?$`, ``},
	{`cocksucker`, ``},
	{`^pussy$`, ``},
	{`^slut`, ``},
	{`^whore`, ``},
	{`^wanker`, ``},
	{`^twat$`, ``},
	{`^bastard`, ``},
	{`^retard`, `^retard(aci|ati|ant|er)`},
	{`^prick$`, ``},
})

var vowels = map[rune]string{'a': "[aá]", 'e': "[eé]", 'i': "[ií]", 'o': "[oóöő]", 'u': "[uúüű]"}

func compileBad(rules [][2]string) []badWord {
	// minden betű ismétlődhet; "gg", "ss" (két betű) legalább kettőt kíván: segg, de nem segít
	pattern := func(p string) *regexp.Regexp {
		if p == "" {
			return nil
		}
		var b strings.Builder
		for _, r := range p {
			switch {
			case vowels[r] != "":
				b.WriteString(vowels[r] + "+")
			case unicode.IsLetter(r):
				b.WriteString(string(unicode.ToLower(r)) + "+")
			default:
				b.WriteRune(r)
			}
		}
		return regexp.MustCompile(b.String())
	}
	var out []badWord
	for _, r := range rules {
		out = append(out, badWord{pattern(r[0]), pattern(r[1])})
	}
	return out
}

// a magyar ékezetek megmaradnak (a minták kezelik), a többi az alapbetűre vált
var foldRune = map[rune]rune{
	'à': 'a', 'â': 'a', 'ä': 'a', 'è': 'e', 'ê': 'e', 'ë': 'e', 'ì': 'i', 'î': 'i', 'ï': 'i',
	'ò': 'o', 'ô': 'o', 'õ': 'o', 'ù': 'u', 'û': 'u',
	'0': 'o', '1': 'i', '3': 'e', '4': 'a', '5': 's', '7': 't', '@': 'a', '$': 's',
	'а': 'a', 'е': 'e', 'о': 'o', 'с': 'c', 'р': 'p', 'і': 'i', 'к': 'k', 'у': 'y', 'х': 'x', 'ѕ': 's', // cirill
}

// a szó részének számít (a "leet" jelek is)
func wordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '@' || r == '$'
}

func foldWord(w string) string {
	return strings.Map(func(r rune) rune {
		if r >= 0xFF01 && r <= 0xFF5E { // teljes szélességű jelek
			r -= 0xFEE0
		}
		r = unicode.ToLower(r)
		if f, ok := foldRune[r]; ok {
			return f
		}
		return r
	}, w)
}

func isBad(word string) bool {
	w := foldWord(word)
	for _, bw := range badWords {
		if bw.re.MatchString(w) && (bw.ok == nil || !bw.ok.MatchString(w)) {
			return true
		}
	}
	return false
}

// hasProfanity: van-e benne tiltott szó (a nevekben és a szobanevekben nem lehet).
func hasProfanity(s string) bool {
	return cleanProfanity(s) != s
}

// cleanProfanity: a tiltott szavak az első betűjük után csillagokra cserélve (csevegés).
func cleanProfanity(s string) string {
	rs := []rune(s)
	var b strings.Builder
	for i := 0; i < len(rs); {
		if !wordRune(rs[i]) {
			b.WriteRune(rs[i])
			i++
			continue
		}
		j := i
		for j < len(rs) && wordRune(rs[j]) {
			j++
		}
		word := string(rs[i:j])
		if isBad(word) {
			b.WriteRune(rs[i])
			b.WriteString(strings.Repeat("*", j-i-1))
		} else {
			b.WriteString(word)
		}
		i = j
	}
	return b.String()
}

// Linkek: a csevegésben, a szobanevekben és a nevekben nem lehet linket küldeni, a rövid formát
// (facebook.com, bit.ly/x) sem. A gyakori végződéseket (TLD) figyeli; a magyar mondatokban gyakori
// rövid szavakat (is, no, in) kihagyja, hogy a pont utáni hiányzó szóköz ne számítson linknek; a de,
// se, be, es (és), pl. ezért (és néhány ritkább végződés) csak akkor link, ha útvonal vagy port követi
// ("valami.de/x").
var linkRe = regexp.MustCompile(`(?i)(https?://|www\.|[\p{L}\p{N}][\p{L}\p{N}-]*\.(com|net|org|hu|io|ly|me|co|gg|tv|info|biz|eu|uk|ru|xyz|app|dev|link|site|online|shop|store|tk|ml|ga|cf|gq|cc|us|ca|fr|it|nl|ro|sk|cz|at|ch|dk|fi|pt|gr|tr|ua|cn|jp|kr|br|ai|gl|ws|fm|club|top|live|news|blog|page|world|today|fun|space|website|tech|pro|cloud|games|chat|social|xxx|cam|vip|bet|casino|porn|sex)([^\p{L}\p{N}]|$)|[\p{L}\p{N}][\p{L}\p{N}-]*\.(de|se|be|es|pl|to|im|la|gy|lol|win|icu|wtf|party)(/[\p{L}\p{N}]|:\d))`)

func hasLink(s string) bool {
	return linkRe.MatchString(s)
}
