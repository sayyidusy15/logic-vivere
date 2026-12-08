<script setup>
import { ref } from 'vue'

// state list data dari Spaceflight News API
const articles = ref([])
const isLoading = ref(false)

// fugnsi button
async function loadArticles() {
  isLoading.value = true
  try {
    const response = await fetch('https://api.spaceflightnewsapi.net/v4/articles/')
    const data = await response.json()
    articles.value = data.results
  } catch (error) {
    alert('Gagal mengambil data API: ' + error.message)
  } finally {
    isLoading.value = false
  }
}
</script>

<template>
  <div class="container">
    <h1>Test Logic Developer - Vivere Group</h1>

    <!--DATA DARI SPACEFLIGHT NEWS -->
    <section class="card">
      <h2>1. Data Spaceflight News API</h2>
      <button @click="loadArticles" :disabled="isLoading">
        {{ isLoading ? 'Memuat data...' : 'Tampilkan Data API' }}
      </button>

      <table v-if="articles.length > 0" border="1" cellpadding="8" cellspacing="0">

        <thead>
          <tr>
            <th>id</th>
            <th>title</th>
            <th>image_url</th>
            <th>launches</th>
          </tr>
        </thead>

        <tbody>
          <tr v-for="item in articles" :key="item.id">
            <td>{{ item.id }}</td>
            <td>{{ item.title }}</td>
            <td>
              <img :src="item.image_url" alt="gambar" width="120" />
            </td>
            <td>
              <small>{{ item.image_url }}</small>
            </td>
            <td>
              <span v-if="item.launches.length === 0">-</span>
              <ul v-else>
                <li v-for="launch in item.launches" :key="launch.launch_id">
                  {{ launch.provider }} ({{ launch.launch_id }})
                </li>
              </ul>
            </td>
          </tr>
        </tbody>

      </table>
    </section>
  </div>
</template>