<script setup>
import { ref, watch } from 'vue'

const props = defineProps({
  editingNews: {
    type: Object,
    default: null
  }
})

const emit = defineEmits(['saved', 'cancel'])

// === STATE & FUNGSI FORM INPUT BERITA ===
const form = ref({
  judul_berita: '',
  tanggal_release: '',
  category: [], 
  status: 'Active' 
})

// mode edit: isi form dengan data baris yang dipilih
watch(
  () => props.editingNews,
  (news) => {
    if (news) {
      form.value = {
        judul_berita: news.judul_berita,
        tanggal_release: news.tanggal_release,
        category: news.category ? news.category.split(', ') : [],
        status: news.status
      }
    } else {
      cancelEdit()
    }
  }
)

function toggleCategory(cat) {
  const index = form.value.category.indexOf(cat)
  if (index === -1) {
    form.value.category.push(cat)
  } else {
    form.value.category.splice(index, 1)
  }
}

// Batal edit dan kosongkan form kembali
function cancelEdit() {
  form.value = {
    judul_berita: '',
    tanggal_release: '',
    category: [],
    status: 'Active'
  }
  emit('cancel')
}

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
  const isEdit = props.editingNews !== null
  const url = isEdit
    ? `http://localhost:8081/news/${props.editingNews.id}`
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
    emit('saved') // Refresh tabel
  } catch (error) {
    alert('Error: ' + error.message)
  }
}
</script>

<template>
  <!-- FORM INPUT BERITA -->
  <section class="card">
    <h2>{{ editingNews ? '2. Edit Berita' : '2. Form Input Berita' }}</h2>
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

      <button type="submit">{{ editingNews ? 'Update Berita' : 'Simpan Berita' }}</button>
      <button v-if="editingNews" type="button" class="btn-cancel" @click="cancelEdit">Batal</button>
    </form>
  </section>
</template>