import './app.css';
import { createRoot } from 'react-dom/client';
import { App } from './app';

const dark = matchMedia('(prefers-color-scheme: dark)');
const applyTheme = () => document.documentElement.classList.toggle('dark', dark.matches);
dark.addEventListener('change', applyTheme);
applyTheme();

createRoot(document.getElementById('root')!).render(<App />);
