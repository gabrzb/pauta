package main

import (
	"context"
	"crypto/rand"
	"errors"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"
)

// types are the files a server takes, and the only ones the app opens: a
// "fatura.bat" passes for plain text on the server, and would run on Windows.
var types = map[string]string{
	".pdf":  "application/pdf",
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".png":  "image/png",
	".gif":  "image/gif",
	".webp": "image/webp",
	".heic": "image/heic",
	".csv":  "text/csv",
	".txt":  "text/plain",
	".xls":  "application/vnd.ms-excel",
	".xlsx": "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
	".ods":  "application/vnd.oasis.opendocument.spreadsheet",
	".doc":  "application/msword",
	".docx": "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
	".odt":  "application/vnd.oasis.opendocument.text",
}

// transfers have as long as the server's signed addresses last.
var transfers = &http.Client{Timeout: 10 * time.Minute}

// File is one the person picked. The page only gets its ID, never the path, so
// it can send nothing they didn't choose.
type File struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Size int64  `json:"size"`
}

// Dropped are files let go over the window, at a point of its page.
type Dropped struct {
	Files []File `json:"files"`
	Error string `json:"error"`
	X     int    `json:"x"`
	Y     int    `json:"y"`
}

// FilesDropped tells the page that files were dropped on it.
var FilesDropped = mygo.NewEvent[Dropped]("files-dropped")

func (s *Server) dropped(e *mygo.FileDropEvent) Dropped {
	files, err := s.pick(e.Paths)
	drop := Dropped{Files: files, X: e.X, Y: e.Y}
	if err != nil {
		drop.Error = err.Error()
	}

	return drop
}

// PickFiles shows the system's file picker.
func (s *Server) PickFiles(ctx context.Context) ([]File, error) {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: mygo.CallerWindow(ctx), Title: "Anexar arquivos", Multiple: true})
	if err != nil {
		return nil, err
	}

	return s.pick(paths)
}

// PasteFiles takes the files or the image that the person copied. There are none
// when they copied text.
func (s *Server) PasteFiles() ([]File, error) {
	paths, err := mygo.Clipboard.ReadFiles()
	if err != nil && !errors.Is(err, transfer.ErrFormat) {
		log.Println("reading copied files:", err)
	}

	return s.paste(paths, mygo.Clipboard.ReadText(), mygo.Clipboard.ReadImage())
}

func (s *Server) paste(paths []string, text string, image []byte) ([]File, error) {
	if len(paths) > 0 || text != "" || len(image) == 0 {
		return s.pick(paths)
	}
	dir, err := newDownload()
	if err != nil {
		return nil, err
	}
	path := filepath.Join(dir, "imagem.png")
	if err := os.WriteFile(path, image, 0o600); err != nil {
		return nil, err
	}

	return s.pick([]string{path})
}

func (s *Server) pick(paths []string) ([]File, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.picked == nil {
		s.picked = map[string]string{}
	}
	list := []File{}
	for _, path := range paths {
		info, err := os.Stat(path)
		if err != nil {
			log.Println("picking a file:", err)

			return nil, errors.New("Não foi possível ler o arquivo escolhido.")
		}
		if info.IsDir() {
			return nil, errors.New("Não dá para anexar uma pasta. Escolha os arquivos dela.")
		}
		id := rand.Text()
		s.picked[id] = path
		list = append(list, File{ID: id, Name: filepath.Base(path), Size: info.Size()})
	}

	return list, nil
}

// Upload sends a picked file and returns its id for Send, telling the percentage
// sent on the way.
func (s *Server) Upload(ctx context.Context, workspace, conversation, id string, sent *mygo.Channel[int]) (int64, error) {
	return s.upload(ctx, workspace, conversation, id, func(percent int) { _ = sent.Send(percent) })
}

func (s *Server) upload(ctx context.Context, workspace, conversation, id string, report func(percent int)) (int64, error) {
	s.mu.Lock()
	path := s.picked[id]
	s.mu.Unlock()
	conv, err := strconv.ParseInt(conversation, 10, 64)
	if err != nil {
		return 0, err
	}
	file, err := os.Open(path)
	if err != nil {
		log.Println("opening a picked file:", err)

		return 0, errors.New("Não foi possível ler o arquivo escolhido.")
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return 0, err
	}
	if info.Size() == 0 {
		return 0, errors.New("O arquivo está vazio.")
	}
	mime := types[strings.ToLower(filepath.Ext(path))]
	if mime == "" {
		mime = "application/octet-stream"
	}
	var signed struct {
		ID      int64       `json:"id"`
		URL     string      `json:"url"`
		Method  string      `json:"method"`
		Headers http.Header `json:"headers"`
	}
	err = s.call(ctx, http.MethodPost, "/w/"+url.PathEscape(workspace)+"/uploads",
		map[string]any{"conversation_id": conv, "name": filepath.Base(path), "size": info.Size(), "mime": mime}, &signed)
	if err != nil {
		return 0, err
	}
	req, err := http.NewRequestWithContext(ctx, signed.Method, signed.URL, &progress{Reader: file, size: info.Size(), report: report})
	if err != nil {
		return 0, err
	}
	for name, values := range signed.Headers {
		req.Header[http.CanonicalHeaderKey(name)] = values
	}
	req.Header.Del("Host")
	req.ContentLength = info.Size()
	res, err := move(req)
	if err != nil {
		return 0, errors.New("O envio do arquivo falhou. Tente de novo.")
	}
	res.Body.Close()
	s.mu.Lock()
	delete(s.picked, id)
	s.mu.Unlock()

	return signed.ID, nil
}

// progress reports each new percentage of what is read from it.
type progress struct {
	io.Reader
	size, done int64
	percent    int
	report     func(percent int)
}

func (p *progress) Read(b []byte) (int, error) {
	n, err := p.Reader.Read(b)
	p.done += int64(n)
	if percent := int(p.done * 100 / p.size); percent > p.percent {
		p.percent = percent
		p.report(percent)
	}

	return n, err
}

// FileURL is where the page loads an image from, for the next few minutes.
func (s *Server) FileURL(ctx context.Context, workspace, id string) (string, error) {
	res, err := fetch[struct {
		URL string `json:"url"`
	}](s, ctx, http.MethodGet, "/w/"+url.PathEscape(workspace)+"/files/"+url.PathEscape(id), nil)

	return res.URL, err
}

// OpenFile opens an attachment in the system's app for it.
func (s *Server) OpenFile(ctx context.Context, workspace, id, name string) error {
	if types[strings.ToLower(filepath.Ext(cleanName(name)))] == "" {
		return errors.New("O Pauta não abre este tipo de arquivo. Você pode salvar uma cópia.")
	}
	path, err := s.download(ctx, workspace, id, name)
	if err != nil {
		return err
	}
	if err := mygo.Shell.OpenPath(path); err != nil {
		log.Println("opening a file:", err)

		return errors.New("Nenhum aplicativo deste aparelho abriu o arquivo. Você pode salvar uma cópia.")
	}

	return nil
}

// SaveFile asks where to keep a copy of an attachment.
func (s *Server) SaveFile(ctx context.Context, workspace, id, name string) error {
	path, err := s.download(ctx, workspace, id, name)
	if err != nil {
		return err
	}
	if _, err := mygo.Dialog.SaveCopy(path, cleanName(name)); err != nil {
		log.Println("saving a file:", err)

		return errors.New("Não foi possível salvar o arquivo.")
	}

	return nil
}

func (s *Server) download(ctx context.Context, workspace, id, name string) (string, error) {
	failed := errors.New("Não foi possível baixar o arquivo. Tente de novo.")
	address, err := s.FileURL(ctx, workspace, id)
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return "", err
	}
	res, err := move(req)
	if err != nil {
		return "", failed
	}
	defer res.Body.Close()
	dir, err := newDownload()
	if err != nil {
		return "", err
	}
	path := filepath.Join(dir, cleanName(name))
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return "", err
	}
	_, err = io.Copy(file, res.Body)
	if err := errors.Join(err, file.Close()); err != nil {
		log.Println("downloading a file:", err)

		return "", failed
	}

	return path, nil
}

func newDownload() (string, error) {
	root, err := downloads()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(root, 0o700); err != nil {
		return "", err
	}

	return os.MkdirTemp(root, "")
}

// downloads holds the files opened or pasted since the app started, which main clears.
func downloads() (string, error) {
	cache, err := os.UserCacheDir()

	return filepath.Join(cache, "app.pauta.client", "files"), err
}

func move(req *http.Request) (*http.Response, error) {
	res, err := transfers.Do(req)
	if err == nil && (res.StatusCode < 200 || res.StatusCode > 299) {
		res.Body.Close()
		err = errors.New(res.Status)
	}
	if err != nil {
		// Without the address, whose signature opens the file.
		if u := (*url.Error)(nil); errors.As(err, &u) {
			err = u.Err
		}
		log.Println("moving a file:", err)
	}

	return res, err
}

// cleanName turns the name that a coworker gave a file into one safe to write
// on any system.
func cleanName(name string) string {
	name = strings.Map(func(r rune) rune {
		if r < ' ' || strings.ContainsRune(`<>:"/\|?*`, r) {
			return '-'
		}

		return r
	}, name)
	name = strings.TrimRight(name, ". ")
	if r := []rune(name); len(r) > 100 {
		name = string(r[len(r)-100:])
	}
	if name = strings.TrimLeft(name, ". "); name == "" {
		return "arquivo"
	}

	return name
}
