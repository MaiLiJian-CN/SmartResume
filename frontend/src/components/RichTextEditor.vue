<template>
  <div class="rte">
    <div class="toolbar">
      <label class="sel">
        <span>字号</span>
        <select v-model.number="localFontSize" @change="emitFontSize">
          <option v-for="s in fontSizes" :key="'fs-' + s" :value="s">{{ s }}</option>
        </select>
      </label>
      <label class="sel">
        <span>行距</span>
        <select v-model.number="localLineHeight" @change="emitLineHeight">
          <option v-for="h in lineHeights" :key="'lh-' + h" :value="h">{{ formatLineHeight(h) }}</option>
        </select>
      </label>

      <el-button size="mini" @click="cmd('bold')">B</el-button>
      <el-button size="mini" @click="cmd('italic')">I</el-button>
      <el-button size="mini" @click="cmd('underline')">U</el-button>
      <el-button size="mini" @click="cmd('insertUnorderedList')">• List</el-button>
      <el-button size="mini" @click="cmd('insertOrderedList')">1. List</el-button>
      <el-button size="mini" @click="createLink">Link</el-button>
      <el-button size="mini" @click="cmd('unlink')">Unlink</el-button>
      <el-button size="mini" @click="cmd('removeFormat')">Clear</el-button>
    </div>

    <div
      ref="editor"
      class="editor"
      :class="{ empty: isEmpty }"
      :style="editorStyle"
      contenteditable="true"
      :data-placeholder="placeholder"
      @input="onInput"
      @blur="onInput"
      @paste="onPaste"
    ></div>
  </div>
</template>

<script>
// Minimal rich-text editor for Vue2 without external dependencies.
// Backend must sanitize HTML before persistence to prevent stored XSS.
export default {
  name: 'RichTextEditor',
  props: {
    value: { type: String, default: '' },
    placeholder: { type: String, default: '请输入内容' },
    fontSize: { type: Number, default: 13 },
    lineHeight: { type: Number, default: 1.7 }
  },
  data() {
    return {
      internal: '',
      localFontSize: 13,
      localLineHeight: 1.7,
      fontSizes: [12, 13, 14, 16, 18, 20, 22],
      lineHeights: [1.0, 1.2, 1.4, 1.6, 1.7, 1.8, 2.0, 2.2]
    }
  },
  computed: {
    editorStyle() {
      const fs = Number(this.localFontSize || this.fontSize || 13)
      const lh = Number(this.localLineHeight || this.lineHeight || 1.7)
      return {
        fontSize: `${fs}px`,
        lineHeight: String(lh)
      }
    },
    isEmpty() {
      const t = (this.internal || '')
        .replace(/<br\s*\/?\s*>/gi, '')
        .replace(/&nbsp;/g, ' ')
        .replace(/<[^>]+>/g, '')
        .trim()
      return t === ''
    }
  },
  watch: {
    value: {
      immediate: true,
      handler(next) {
        const n = next || ''
        if (n === this.internal) return
        this.internal = n
        this.setHTML(n)
      }
    },
    fontSize: {
      immediate: true,
      handler(v) {
        const n = Number(v || 13)
        this.localFontSize = n
      }
    },
    lineHeight: {
      immediate: true,
      handler(v) {
        const n = Number(v || 1.7)
        this.localLineHeight = n
      }
    }
  },
  mounted() {
    this.setHTML(this.value || '')
  },
  methods: {
    emitFontSize() {
      const v = Number(this.localFontSize || 13)
      this.$emit('update:fontSize', v)
      this.$emit('update:font-size', v)
      this.$emit('font-size-change', v)
    },
    emitLineHeight() {
      const v = Number(this.localLineHeight || 1.7)
      this.$emit('update:lineHeight', v)
      this.$emit('update:line-height', v)
      this.$emit('line-height-change', v)
    },
    formatLineHeight(v) {
      const n = Number(v)
      if (!Number.isFinite(n)) return String(v)
      return n.toFixed(1)
    },
    setHTML(html) {
      const el = this.$refs.editor
      if (!el) return
      if (el.innerHTML !== html) {
        el.innerHTML = html
      }
    },
    onInput() {
      const el = this.$refs.editor
      if (!el) return
      const html = el.innerHTML || ''
      this.internal = html
      this.$emit('input', html)
      this.$emit('change', html)
    },
    cmd(name) {
      this.$refs.editor && this.$refs.editor.focus()
      document.execCommand(name, false, null)
      this.onInput()
    },
    createLink() {
      this.$refs.editor && this.$refs.editor.focus()
      const url = window.prompt('请输入链接 URL（如 https://example.com）')
      if (!url) return
      document.execCommand('createLink', false, url)
      this.onInput()
    },
    onPaste(e) {
      // Keep paste reasonably clean: prefer plain text to avoid style soup.
      // Users can still format with toolbar after paste.
      if (!e || !e.clipboardData) return
      e.preventDefault()
      const text = e.clipboardData.getData('text/plain') || ''
      document.execCommand('insertText', false, text)
      this.onInput()
    }
  }
}
</script>

<style scoped>
.rte {
  border: 1px solid #e5e7eb;
  border-radius: 8px;
  overflow: hidden;
  background: #fff;
}
.toolbar {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  padding: 8px;
  border-bottom: 1px solid #eef2f7;
  background: #fafafa;
}
.sel {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding-right: 6px;
  margin-right: 6px;
  border-right: 1px solid #e5e7eb;
}
.sel span {
  font-size: 12px;
  color: #6b7280;
}
.sel select {
  height: 26px;
  border: 1px solid #e5e7eb;
  border-radius: 6px;
  padding: 0 6px;
  font-size: 12px;
  background: #fff;
  color: #111827;
}
.editor {
  min-height: 120px;
  padding: 10px 12px;
  outline: none;
  color: #111827;
}
.editor.empty:before {
  content: attr(data-placeholder);
  color: #9ca3af;
}
</style>
