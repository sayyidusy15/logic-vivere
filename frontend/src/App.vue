<script setup>
import { ref, onMounted } from 'vue'

// state list data dari Spaceflight News API
const articles = ref([])
const editingId = ref(null)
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

// === STATE & FUNGSI FORM INPUT BERITA ===
const form = ref({
  judul_berita: '',
  tanggal_release: '',
  category: [], 
  status: 'Active' 
})

function toggleCategory(cat) {
  const index = form.value.category.indexOf(cat)
  if (index === -1) {
    form.value.category.push(cat)
  } else {
    form.value.category.splice(index, 1)
  }
}
// mode edit: isi form dengan data baris yang dipilih
function startEdit(news) {
  editingId.value = news.id
  form.value = {
    judul_berita: news.judul_berita,
    tanggal_release: news.tanggal_release,
    category: news.category ? news.category.split(', ') : [],
    status: news.status
  }
}

// Batal edit dan kosongkan form kembali
function cancelEdit() {
  editingId.value = null
  form.value = {
    judul_berita: '',
    tanggal_release: '',
    category: [],
    status: 'Active'
  }
}

// --------------
const newsList = ref([])

// Ambil dta berita
async function loadNews() {
  try {
    const response = await fetch('http://localhost:8081/news')
    newsList.value = await response.json()
  } catch (error) {
    console.error('Gagal mengambil data berita:', error)
  }
}

// Jalankan otomatis saat halaman pertama dibuka
onMounted(() => {
  loadNews()
})

async function saveNews() {
  if (!form.value.judul_berita || !form.value.tanggal_release || form.value.category.length === 0) {
    alert('Harap isi semua field dan pilih minimal 1 kategori!')
    return
  }

  const payload = {
    judul_berita: form.value.judul_berita,
    tanggal_release: form.value.tanggal_release,
    category: form.value.category.join(', '),
    status: form.value.status
  }

  // Tentukan URL dan HTTP method berdasarkan apakah sedang edit atau tambah baru
  const isEdit = editingId.value !== null
  const url = isEdit
    ? `http://localhost:8081/news/${editingId.value}`
    : 'http://localhost:8081/news'
  const method = isEdit ? 'PUT' : 'POST'

  try {
    const response = await fetch(url, {
      method: method,
      headers: {
        'Content-Type': 'application/json'
      },
      body: JSON.stringify(payload)
    })

    if (!response.ok) {
      throw new Error('Gagal menyimpan data ke server')
    }

    alert(isEdit ? 'Data berita berhasil diperbarui!' : 'Data berita berhasil disimpan ke MySQL!')

    cancelEdit() // Reset form & kembalikan editingId ke null
    loadNews()   // Refresh tabel
  } catch (error) {
    alert('Error: ' + error.message)
  }
}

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
    loadNews()
  } catch (error) {
    alert('Error: ' + error.message)
  }
}

</script>

<template>
  <div class="container">
    <h1>Test Logic Developer - Vivere Group</h1>

    <!-- DATA DARI SPACEFLIGHT NEWS -->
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
              <br />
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

    <!-- FORM INPUT BERITA -->
    <section class="card">
      <h2>{{ editingId ? '2. Edit Berita' : '2. Form Input Berita' }}</h2>
      <form @submit.prevent="saveNews">
        <div class="form-group">
          <label>Judul Berita</label>
          <input type="text" v-model="form.judul_berita" class="form-control" placeholder="Masukkan judul berita" />
        </div>

        <div class="form-group">
          <label>Tanggal Release</label>
          <input type="date" v-model="form.tanggal_release" class="form-control" />
        </div>

        <div class="form-group">
          <label>Category (Klik untuk pilih / batal pilih)</label>
          <select v-model="form.category" multiple class="form-control" size="4">
            <option
              v-for="cat in ['POLITIK', 'RELIGI', 'KEUANGAN', 'OLAHRAGA']"
              :key="cat"
              :value="cat"
              @mousedown.prevent="toggleCategory(cat)"
            >
              {{ cat }}
            </option>
          </select>
        </div>

        <div class="form-group radio-group">
          <label>Status</label>
          <label>
            <input type="radio" value="Active" v-model="form.status" /> Active
          </label>
          <label>
            <input type="radio" value="Non active" v-model="form.status" /> Non active
          </label>
        </div>

        <button type="submit">{{ editingId ? 'Update Berita' : 'Simpan Berita' }}</button>
        <button v-if="editingId" type="button" class="btn-cancel" @click="cancelEdit">Batal</button>
      </form>
    </section>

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
              <button class="btn-edit" @click="startEdit(news)">Edit</button>
              <button class="btn-delete" @click="deleteNews(news.id)">Delete</button>
            </td>
          </tr>
        </tbody>
      </table>
    </section>
  </div>
</template>