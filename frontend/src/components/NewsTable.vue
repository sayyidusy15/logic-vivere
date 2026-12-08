<script setup>
defineProps({
  newsList: {
    type: Array,
    required: true
  }
})

const emit = defineEmits(['edit', 'deleted'])

// hapus data berdasarkan id
async function deleteNews(id) {
  if (!confirm('Yakin ingin menghapus data ini?')) return

  try {
    const response = await fetch(`http://localhost:8081/news/${id}`, {
      method: 'DELETE'
    })

    if (!response.ok) {
      throw new Error('Gagal menghapus data')
    }

    alert('Data berhasil dihapus!')
    emit('deleted')
  } catch (error) {
    alert('Error: ' + error.message)
  }
}
</script>

<template>
  <!-- LIST DATA BERITA DARI MYSQL -->
  <section class="card">
    <h2>3. List Data Berita (MySQL)</h2>

    <p v-if="newsList.length === 0">Belum ada data berita tersimpan.</p>

    <table v-else border="1" cellpadding="8" cellspacing="0">
      <thead>
        <tr>
          <th>No</th>
          <th>Judul Berita</th>
          <th>Tanggal Release</th>
          <th>Category</th>
          <th>Status</th>
          <th>Aksi</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="(news, index) in newsList" :key="news.id">
          <td>{{ index + 1 }}</td>
          <td>{{ news.judul_berita }}</td>
          <td>{{ news.tanggal_release }}</td>
          <td>{{ news.category }}</td>
          <td>{{ news.status }}</td>
          <td>
            <button class="btn-edit" @click="emit('edit', news)">Edit</button>
            <button class="btn-delete" @click="deleteNews(news.id)">Delete</button>
          </td>
        </tr>
      </tbody>
    </table>
  </section>
</template>