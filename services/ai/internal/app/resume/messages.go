package resume

import (
	"strings"

	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
)

// messages are the deterministic texts of an analysis in one language
// (ADR-0024 §6).
type messages struct {
	issues       map[string]string
	sections     map[string][2]string
	short        [2]string
	long         [2]string
	keywordsText [2]string
}

var messagesID = messages{
	issues: map[string]string{
		"no_email":    "Alamat email tidak ditemukan",
		"no_phone":    "Nomor telepon tidak ditemukan",
		"no_bullets":  "Tidak ada poin-poin (bullet) untuk merinci pengalaman",
		"long_lines":  "Banyak baris yang sangat panjang dan sulit dipindai",
		"all_caps":    "Terlalu banyak teks dalam huruf kapital semua",
		"mixed_dates": "Format tanggal tidak konsisten (nama bulan bercampur angka)",
	},
	sections: map[string][2]string{
		"contact":    {"Informasi kontak tidak ditemukan", "Cantumkan email dan nomor telepon aktif di bagian atas resume."},
		"experience": {"Bagian Pengalaman tidak ditemukan", "Tambahkan bagian berjudul \"Pengalaman\" berisi magang, proyek, atau organisasi."},
		"education":  {"Bagian Pendidikan tidak ditemukan", "Tambahkan bagian berjudul \"Pendidikan\" dengan jenjang, jurusan, dan kampus."},
		"skills":     {"Bagian Keahlian tidak ditemukan", "Tambahkan bagian berjudul \"Keahlian\" yang mendaftar skill teknis dan alat yang kamu kuasai."},
		"summary":    {"Ringkasan profil tidak ditemukan", "Tambahkan 2–3 kalimat ringkasan di awal tentang tujuan dan kekuatanmu."},
	},
	short:        [2]string{"Resume terlalu singkat", "Rinci pengalaman, proyek, dan pencapaian hingga sekitar 250–900 kata."},
	long:         [2]string{"Resume terlalu panjang", "Untuk level pemula, ringkas menjadi 1–2 halaman dengan poin yang paling relevan."},
	keywordsText: [2]string{"Kata kunci penting belum muncul", "Tambahkan, bila memang kamu kuasai: %s."},
}

var messagesEN = messages{
	issues: map[string]string{
		"no_email":    "No email address found",
		"no_phone":    "No phone number found",
		"no_bullets":  "No bullet points to break down your experience",
		"long_lines":  "Many very long lines that are hard to scan",
		"all_caps":    "Too much text in all capitals",
		"mixed_dates": "Inconsistent date format (month names mixed with numbers)",
	},
	sections: map[string][2]string{
		"contact":    {"Contact information is missing", "Put an email address and an active phone number at the top."},
		"experience": {"No Experience section", "Add a section titled \"Experience\" with internships, projects or organizations."},
		"education":  {"No Education section", "Add a section titled \"Education\" with your degree, major and school."},
		"skills":     {"No Skills section", "Add a section titled \"Skills\" listing the technical skills and tools you know."},
		"summary":    {"No profile summary", "Open with a 2–3 sentence summary of your goal and strengths."},
	},
	short:        [2]string{"The resume is short", "Describe your experience, projects and results in about 250–900 words."},
	long:         [2]string{"The resume is long", "For entry-level roles, keep it to 1–2 pages with the most relevant points."},
	keywordsText: [2]string{"Important keywords are missing", "Add, where true for you: %s."},
}

func messagesFor(l domain.Language) messages {
	if l == domain.LangEN {
		return messagesEN
	}
	return messagesID
}

func (m messages) issue(code string) string { return m.issues[code] }

func (m messages) section(key string, sev domain.Priority) domain.Suggestion {
	t := m.sections[key]
	return domain.Suggestion{Type: domain.SuggestSection, Severity: sev, Message: t[0], Suggestion: t[1]}
}

func (m messages) length(short bool) domain.Suggestion {
	if short {
		return domain.Suggestion{Type: domain.SuggestLength, Severity: domain.PriorityMedium, Message: m.short[0], Suggestion: m.short[1]}
	}
	return domain.Suggestion{Type: domain.SuggestLength, Severity: domain.PriorityLow, Message: m.long[0], Suggestion: m.long[1]}
}

// keywords lists at most 8 missing keywords.
func (m messages) missingKeywords(missing []string, sev domain.Priority) domain.Suggestion {
	list := missing[:min(len(missing), 8)]
	return domain.Suggestion{
		Type: domain.SuggestKeyword, Severity: sev, Message: m.keywordsText[0],
		Suggestion: strings.Replace(m.keywordsText[1], "%s", strings.Join(list, ", "), 1),
	}
}
