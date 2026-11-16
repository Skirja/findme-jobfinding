// Package applicationstest holds in-memory fakes of the application ports
// that are not the database: User's resumes, profiles and skill catalog,
// the snapshot storage and the media signer.
package applicationstest

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/job/internal/app/applications"
	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
)

// PDF is a minimal file that passes the PDF magic-byte check.
func PDF(text string) []byte { return []byte("%PDF-1.7\n" + text) }

// Resume is one stored resume of the fake User.
type Resume struct {
	ID          uuid.UUID
	FileName    string
	ContentType string
	Body        []byte
	// BadChecksum makes User report a checksum that does not match Body.
	BadChecksum bool
}

// User fakes User's resume reads (GetApplicationResume), profiles
// (GetUserProfile) and skills (GetSkills). Download URLs are
// "mem://<resume id>", served by Files.
type User struct {
	mu       sync.Mutex
	resumes  map[uuid.UUID][]*Resume
	profiles map[uuid.UUID]applications.Profile
	skills   map[uuid.UUID]applications.Skill
	down     bool
	// skillsDown fails GetSkills alone.
	skillsDown bool
	calls      int
}

// NewUser creates a fake with no users.
func NewUser() *User {
	return &User{
		resumes: map[uuid.UUID][]*Resume{}, profiles: map[uuid.UUID]applications.Profile{},
		skills: map[uuid.UUID]applications.Skill{},
	}
}

// AddResume stores a resume of a user; the first one is the primary.
func (u *User) AddResume(user uuid.UUID, r Resume) uuid.UUID {
	u.mu.Lock()
	defer u.mu.Unlock()
	if r.ID == uuid.Nil {
		r.ID = uuid.Must(uuid.NewV7())
	}
	if r.ContentType == "" {
		r.ContentType = "application/pdf"
	}
	if r.FileName == "" {
		r.FileName = "cv.pdf"
	}
	cp := r
	u.resumes[user] = append(u.resumes[user], &cp)
	return r.ID
}

// ReplaceResume changes the bytes of a stored resume (the seeker uploads a
// new version).
func (u *User) ReplaceResume(user, id uuid.UUID, body []byte) {
	u.mu.Lock()
	defer u.mu.Unlock()
	for _, r := range u.resumes[user] {
		if r.ID == id {
			r.Body = body
		}
	}
}

// DeleteResumes removes every resume of a user.
func (u *User) DeleteResumes(user uuid.UUID) {
	u.mu.Lock()
	defer u.mu.Unlock()
	delete(u.resumes, user)
}

// SetProfile stores a profile.
func (u *User) SetProfile(user uuid.UUID, p applications.Profile) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.profiles[user] = p
}

// RemoveProfile forgets a profile, as for a deleted account.
func (u *User) RemoveProfile(user uuid.UUID) {
	u.mu.Lock()
	defer u.mu.Unlock()
	delete(u.profiles, user)
}

// SetSkill stores a master-list skill.
func (u *User) SetSkill(id uuid.UUID, sk applications.Skill) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.skills[id] = sk
}

// SetDown switches the fake between reachable and unavailable.
func (u *User) SetDown(down bool) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.down = down
}

// SetSkillsDown makes GetSkills alone unavailable while the other reads
// still answer.
func (u *User) SetSkillsDown(down bool) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.skillsDown = down
}

// Calls counts the resume reads.
func (u *User) Calls() int {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.calls
}

func (u *User) body(id uuid.UUID) ([]byte, bool) {
	u.mu.Lock()
	defer u.mu.Unlock()
	for _, list := range u.resumes {
		for _, r := range list {
			if r.ID == id {
				return append([]byte(nil), r.Body...), true
			}
		}
	}
	return nil, false
}

// ApplicationResume implements applications.ResumeSource.
func (u *User) ApplicationResume(_ context.Context, user uuid.UUID, resumeID *uuid.UUID) (applications.ResumeFile, error) {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.down {
		return applications.ResumeFile{}, domain.ErrUnavailable
	}
	u.calls++
	list := u.resumes[user]
	var r *Resume
	switch {
	case resumeID == nil && len(list) == 0:
		return applications.ResumeFile{}, domain.ErrResumeRequired
	case resumeID == nil:
		r = list[0]
	default:
		for _, c := range list {
			if c.ID == *resumeID {
				r = c
			}
		}
	}
	if r == nil {
		return applications.ResumeFile{}, domain.ErrResumeNotFound
	}
	sum := sha256.Sum256(r.Body)
	checksum := hex.EncodeToString(sum[:])
	if r.BadChecksum {
		checksum = strings.Repeat("0", 64)
	}
	return applications.ResumeFile{
		ID: r.ID, FileName: r.FileName, ContentType: r.ContentType, Checksum: checksum,
		DownloadURL: "mem://" + r.ID.String(),
	}, nil
}

// Profiles implements applications.ProfileDirectory.
func (u *User) Profiles(_ context.Context, ids []uuid.UUID) (map[uuid.UUID]applications.Profile, error) {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.down {
		return nil, domain.ErrUnavailable
	}
	out := map[uuid.UUID]applications.Profile{}
	for _, id := range ids {
		if p, ok := u.profiles[id]; ok {
			out[id] = p
		}
	}
	return out, nil
}

// Catalog implements applications.SkillCatalog.
func (u *User) Catalog(_ context.Context, ids []uuid.UUID) (map[uuid.UUID]applications.Skill, error) {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.down || u.skillsDown {
		return nil, domain.ErrUnavailable
	}
	out := map[uuid.UUID]applications.Skill{}
	for _, id := range ids {
		if sk, ok := u.skills[id]; ok {
			out[id] = sk
		}
	}
	return out, nil
}

// Files fakes the snapshot bucket; it downloads the "mem://" URLs of User.
type Files struct {
	mu      sync.Mutex
	user    *User
	objects map[string][]byte
	types   map[string]string
	puts    map[string]time.Time
	putN    int
	// FailPut makes the next Put fail.
	FailPut bool
	delay   time.Duration
}

// NewFiles creates an empty bucket that downloads from user.
func NewFiles(user *User) *Files {
	return &Files{user: user, objects: map[string][]byte{}, types: map[string]string{}, puts: map[string]time.Time{}}
}

// Object returns a stored copy.
func (f *Files) Object(key string) ([]byte, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	b, ok := f.objects[key]
	return b, ok
}

// Puts counts the successful Put calls, also of copies deleted since.
func (f *Files) Puts() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.putN
}

// SetDownloadDelay makes every Download take d, as a real transfer does.
func (f *Files) SetDownloadDelay(d time.Duration) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.delay = d
}

// Len counts the stored copies.
func (f *Files) Len() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.objects)
}

// Download implements applications.SnapshotFiles.
func (f *Files) Download(_ context.Context, url string, limit int64) ([]byte, error) {
	f.mu.Lock()
	delay := f.delay
	f.mu.Unlock()
	time.Sleep(delay)
	id, err := uuid.Parse(strings.TrimPrefix(url, "mem://"))
	if err != nil {
		return nil, domain.ErrUnavailable
	}
	b, ok := f.user.body(id)
	if !ok {
		return nil, domain.ErrUnavailable
	}
	if int64(len(b)) > limit {
		return nil, domain.ErrInvalidFile
	}
	return b, nil
}

// Put implements applications.SnapshotFiles.
func (f *Files) Put(_ context.Context, key, contentType string, body []byte) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.FailPut {
		f.FailPut = false
		return domain.ErrUnavailable
	}
	f.objects[key] = append([]byte(nil), body...)
	f.types[key] = contentType
	f.puts[key] = time.Now()
	f.putN++
	return nil
}

// Delete implements applications.SnapshotFiles.
func (f *Files) Delete(_ context.Context, key string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.objects, key)
	delete(f.types, key)
	delete(f.puts, key)
	return nil
}

// DownloadURL implements applications.SnapshotFiles.
func (f *Files) DownloadURL(_ context.Context, key string) (string, time.Time, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.objects[key]; !ok {
		return "", time.Time{}, domain.ErrNotFound
	}
	return "https://s3.test/findme-resumes/" + key + "?signed", time.Now().Add(5 * time.Minute), nil
}

// Backdate makes a stored copy look stored at t.
func (f *Files) Backdate(key string, t time.Time) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.puts[key] = t
}

// Stale implements applications.SnapshotFiles.
func (f *Files) Stale(_ context.Context, before time.Time) ([]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []string
	for k, t := range f.puts {
		if strings.HasPrefix(k, applications.SnapshotPrefix) && t.Before(before) {
			out = append(out, k)
		}
	}
	return out, nil
}

// Media signs media keys as fake URLs.
type Media struct{}

// AvatarURL implements applications.MediaSigner.
func (Media) AvatarURL(_ context.Context, key string) (string, error) {
	return "https://s3.test/findme-media/" + key + "?signed", nil
}

// LogoURL implements applications.MediaSigner.
func (Media) LogoURL(_ context.Context, key string) (string, error) {
	return "https://s3.test/findme-media/" + key + "?signed", nil
}
