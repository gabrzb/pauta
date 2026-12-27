//go:build e2e

package e2e

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// The first conversation of the seeded database is #general.
const channel = "/w/atlas-logistics/c/1"

func TestJourney(t *testing.T) {
	server := &door{}
	server.unlock(t)
	defer func() { server.lock() }()
	id := fmt.Sprint(time.Now().Unix())

	tiago := logIn(t, "tiago@atlaslog.com.br")

	a := newApp(t, "8001", "8081", "9000")
	a.open()
	a.sees("Conecte ao servidor da sua empresa", "Connect to your company's server")
	a.fill("#address", "http://127.0.0.1:9")
	a.press("Conectar", "Connect")
	a.sees("Não foi possível falar com o servidor", "Couldn't reach the server")
	a.fill("#address", site)
	a.until("connecting, again if the machine is slow", `(() => {
	if (location.pathname === '/login') return true;
	document.querySelector('button[type="submit"]:enabled')?.click();
	return false;
})()`)
	since := time.Now()
	a.fill("#email", "carla@atlaslog.com.br")
	a.fill("#password", password)
	a.press("Entrar")
	a.at("/verify")
	a.fill(`input[aria-label="Dígito 1"]`, codeFor(t, "carla@atlaslog.com.br", since))
	a.at("/w/atlas-logistics")
	a.until("leaving for the channel", `(window.leaving = true, location.href = %s, true)`, channel)
	a.until("opening the channel", `!window.leaving && location.pathname === %s`, channel)

	sent := "Saiu do app " + id
	a.fill(`textarea[placeholder^="Mensagem em"]`, sent)
	a.press("Enviar")
	for end := time.Now().Add(30 * time.Second); ; time.Sleep(500 * time.Millisecond) {
		if page := tiago.get(channel); strings.Contains(page, sent) {
			break
		}
		if time.Now().After(end) {
			t.Fatal("the message sent from the app never reached the other person")
		}
	}

	a.until("listening for new messages", `performance.getEntriesByType('resource').some((r) => r.name.endsWith('/broadcasting/auth') && r.responseEnd > 0)`)
	time.Sleep(2 * time.Second)
	received := "Chegou ao vivo " + id
	tiago.post(channel+"/messages", map[string]any{"body": received})
	a.sees(received)

	name, content := "nota-"+id+".txt", "Conferência da carga "+id
	a.until("attaching a file", `(() => {
	const input = document.querySelector('input[type=file]');
	if (!input) return false;
	const data = new DataTransfer();
	data.items.add(new File([%s], %s, { type: 'text/plain' }));
	input.files = data.files;
	input.dispatchEvent(new Event('change', { bubbles: true }));
	return true;
})()`, content, name)
	a.until("uploading the file", `!!document.querySelector(%s) && !document.body.innerText.includes('enviando ')`, `[aria-label="Remover `+name+`"]`)
	a.press("Enviar")
	a.press("Baixar " + name)
	for end := time.Now().Add(30 * time.Second); ; time.Sleep(500 * time.Millisecond) {
		data, err := a.downloaded(name)
		if err == nil && string(data) == content {
			break
		}
		if time.Now().After(end) {
			t.Fatalf("the download holds %q, %v", data, err)
		}
	}

	a.close()
	a.open()
	a.at("/w/atlas-logistics")

	a.close()
	server.lock()
	a.open()
	a.sees("Sem contato com o servidor", "Can't reach the server")
	server.unlock(t)
	a.press("Tentar de novo", "Try again")
	a.at("/w/atlas-logistics")
}
