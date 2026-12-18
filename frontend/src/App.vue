<script setup lang="ts"></script>

<template>
  <div class="app">
    <header class="top">
      <h1>mtgData</h1>
      <nav class="nav">
        <RouterLink to="/">Inventário</RouterLink>
        <RouterLink to="/locations">Locais</RouterLink>
        <RouterLink to="/decks">Decks</RouterLink>
        <RouterLink to="/want">Want list</RouterLink>
        <RouterLink to="/wishlists">Wish lists</RouterLink>
      </nav>
    </header>
    <main class="main">
      <RouterView />
    </main>
  </div>
</template>

<style>
body { margin: 0; font-family: system-ui, sans-serif; background: #f6f5f2; color: #1f1f1f; }
.top { padding: 16px 24px; background: #1f3a2e; color: #fff; }
.top h1 { margin: 0 0 8px; font-size: 20px; }
.nav { display: flex; gap: 16px; flex-wrap: wrap; }
.nav a { color: #d7efe3; text-decoration: none; }
.nav a.router-link-active { color: #fff; font-weight: 700; text-decoration: underline; }
.main { padding: 24px; }
</style>
