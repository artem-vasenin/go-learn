<script setup>
import { onMounted, ref } from 'vue';

import {
  CreateTodo,
  GetTodos,
  ToggleTodo,
  DeleteTodo,
} from '../wailsjs/go/main/App';

const todos = ref([]);
const title = ref('');
const error = ref('');

const loadTodos = async () => {
  try {
    todos.value = await GetTodos();
  } catch (err) {
    console.error(err);
    error.value = 'Не удалось загрузить задачи';
  }
};

const createTodo = async () => {
  const value = title.value.trim();

  if (!value) {
    return;
  }

  try {
    const todo = await CreateTodo(value);

    todos.value.unshift(todo);

    title.value = '';
  } catch (err) {
    console.error(err);
    error.value = 'Не удалось создать задачу';
  }
};

const toggleTodo = async (id) => {
  try {
    const updatedTodo = await ToggleTodo(id);

    const index = todos.value.findIndex(
        todo => todo.id === id,
    );

    if (index !== -1) {
      todos.value[index] = updatedTodo;
    }
  } catch (err) {
    console.error(err);
    error.value = 'Не удалось изменить задачу';
  }
};

const deleteTodo = async (id) => {
  try {
    await DeleteTodo(id);

    todos.value = todos.value.filter(
        todo => todo.id !== id,
    );
  } catch (err) {
    console.error(err);
    error.value = 'Не удалось удалить задачу';
  }
};

onMounted(loadTodos);
</script>

<template>
  <main>
    <h1>Todo</h1>

    <form @submit.prevent="createTodo">
      <input
          v-model="title"
          type="text"
          placeholder="Новая задача"
      >

      <button type="submit">
        Добавить
      </button>
    </form>

    <p v-if="error">
      {{ error }}
    </p>

    <p v-else-if="todos.length === 0">
      Задач пока нет
    </p>

    <ul v-else>
      <li
          v-for="todo in todos"
          :key="todo.id"
      >
        <label>
          <input
              type="checkbox"
              :checked="todo.completed"
              @change="toggleTodo(todo.id)"
          >

          <span :class="{ completed: todo.completed }">
            {{ todo.title }}
        </span>
        </label>

        <button @click="deleteTodo(todo.id)">
          Удалить
        </button>
      </li>
    </ul>
  </main>
</template>