<script setup>
import { ref, onMounted } from 'vue'
import SpaceflightNews from './components/SpaceflightNews.vue'
import NewsForm from './components/NewsForm.vue'
import NewsTable from './components/NewsTable.vue'

// --------------
const newsList = ref([])
const editingNews = ref(null)

// Ambil dta berita
async function loadNews() {
  try {
    const response = await fetch('http://localhost:8081/news')
    newsList.value = await response.json()
  } catch (error) {
    console.error('Gagal mengambil data berita:', error)
  }
}

function handleSaved() {
  editingNews.value = null
  loadNews()
}

// Jalankan otomatis saat halaman pertama dibuka
onMounted(() => {
  loadNews()
})
</script>

<template>
  <div class="container">
    <h1>Test Logic Developer - Vivere Group</h1>

    <SpaceflightNews />

    <NewsForm
      :editing-news="editingNews"
      @saved="handleSaved"
      @cancel="editingNews = null"
    />

    <NewsTable
      :news-list="newsList"
      @edit="(news) => (editingNews = news)"
      @deleted="loadNews"
    />
  </div>
</template>