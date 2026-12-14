import './style.css';

type Task = {
  id: number;
  title: string;
  completed: boolean;
};

const API_URL = 'http://localhost:8080/api/tasks';
const app = document.querySelector<HTMLDivElement>('#app')!;

app.innerHTML = `
  <main class="container">
    <p class="eyebrow">GO API + TYPESCRIPT</p>
    <h1>Task Manager</h1>
    <p class="subtitle">Contoh aplikasi sederhana dengan Go sebagai backend dan TypeScript sebagai frontend.</p>
    <form id="task-form">
      <input id="task-title" type="text" placeholder="Tulis tugas baru..." required />
      <button type="submit">Tambah</button>
    </form>
    <p id="status" role="status"></p>
    <ul id="task-list"></ul>
  </main>
`;

const form = document.querySelector<HTMLFormElement>('#task-form')!;
const input = document.querySelector<HTMLInputElement>('#task-title')!;
const list = document.querySelector<HTMLUListElement>('#task-list')!;
const status = document.querySelector<HTMLParagraphElement>('#status')!;

async function loadTasks(): Promise<void> {
  try {
    const response = await fetch(API_URL);
    if (!response.ok) throw new Error('Gagal mengambil data dari API');
    const tasks: Task[] = await response.json();
    list.innerHTML = '';

    tasks.forEach((task) => {
      const item = document.createElement('li');
      item.className = task.completed ? 'completed' : '';
      const title = document.createElement('span');
      title.textContent = task.title;

      const toggle = document.createElement('button');
      toggle.className = 'secondary';
      toggle.textContent = task.completed ? 'Batalkan' : 'Selesai';
      toggle.addEventListener('click', async () => {
        await fetch(`${API_URL}/${task.id}`, { method: 'PATCH' });
        await loadTasks();
      });

      const remove = document.createElement('button');
      remove.className = 'danger';
      remove.textContent = 'Hapus';
      remove.addEventListener('click', async () => {
        await fetch(`${API_URL}/${task.id}`, { method: 'DELETE' });
        await loadTasks();
      });

      item.append(title, toggle, remove);
      list.append(item);
    });
    status.textContent = `${tasks.length} tugas`;
  } catch {
    status.textContent = 'Tidak dapat terhubung ke backend. Pastikan Go API berjalan di port 8080.';
  }
}

form.addEventListener('submit', async (event) => {
  event.preventDefault();
  const title = input.value.trim();
  if (!title) return;

  const response = await fetch(API_URL, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ title })
  });

  if (response.ok) {
    input.value = '';
    await loadTasks();
  } else {
    status.textContent = 'Gagal menambahkan tugas.';
  }
});

void loadTasks();
