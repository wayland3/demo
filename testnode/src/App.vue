<template>
  <div class="app">
    <nav>
      <router-link to="/">首页</router-link> |
      <router-link to="/time">时间页面</router-link>
    </nav>
    <hr />
    <router-view />
  </div>
</template>

<style scoped>
.app {
  padding: 20px;
}
nav {
  margin-bottom: 20px;
}
a {
  color: #42b983;
  text-decoration: none;
}
a:hover {
  text-decoration: underline;
}
</style>
