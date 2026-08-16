import './style.css';
import './app.css';

import {GetTodos, CreateTodo, ToggleTodo, DeleteTodo} from '../wailsjs/go/main/App';

document.querySelector('#app').innerHTML = `
    <h1>My Todo</h1>

    <div class="input-box">
        <input id="todo-title" type="text" placeholder="Новая задача">
        <button id="add-todo">Добавить</button>
    </div>

    <div id="todos"></div>
`;

const todosElement = document.getElementById('todos');
const titleElement = document.getElementById('todo-title');
const addButton = document.getElementById('add-todo');

async function loadTodos() {
    try {
        const todos = await GetTodos();

        todosElement.innerHTML = todos
            .map(todo => `
                <div class="todo">
                    <input
                        type="checkbox"
                        class="todo-checkbox"
                        data-id="${todo.id}"
                        ${todo.completed ? 'checked' : ''}
                    >
                    <span>${todo.title}</span>
                    <button class="delete-button" data-id="${todo.id}">Удалить</button>
                </div>
            `)
            .join('');

        const checkboxes = todosElement.querySelectorAll('.todo-checkbox');

        checkboxes.forEach(checkbox => {
            checkbox.addEventListener('change', toggleTodo);
        });

        const deleteButtons = todosElement.querySelectorAll('.delete-button');

        deleteButtons.forEach(button => {
            button.addEventListener('click', deleteTodo);
        });
    } catch (err) {
        console.error(err);
    }
}

addButton.addEventListener('click', async () => {
    const title = titleElement.value.trim();

    if (!title) {
        return;
    }

    try {
        await CreateTodo(title);

        titleElement.value = '';

        await loadTodos();
    } catch (err) {
        console.error(err);
    }
});

async function toggleTodo(event) {
    const id = Number(event.target.dataset.id);

    try {
        await ToggleTodo(id);
        await loadTodos();
    } catch (err) {
        console.error(err);
    }
}

async function deleteTodo(event) {
    const id = Number(event.target.dataset.id);

    try {
        await DeleteTodo(id);
        await loadTodos();
    } catch (err) {
        console.error(err);
    }
}

loadTodos();
