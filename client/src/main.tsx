import './app.css';
import { createRoot } from 'react-dom/client';

const dark = matchMedia('(prefers-color-scheme: dark)');
const applyTheme = () => document.documentElement.classList.toggle('dark', dark.matches);
dark.addEventListener('change', applyTheme);
applyTheme();

const language = document.documentElement.lang.slice(0, 2);
const load = {
    pt: () => import('@/lang/pt/load'),
    en: () => import('@/lang/en/load'),
    es: () => import('@/lang/es/load'),
}[language as 'pt' | 'en' | 'es'];

void load()
    .then(() => import('./app'))
    .then(({ App }) => createRoot(document.getElementById('root')!).render(<App />));
