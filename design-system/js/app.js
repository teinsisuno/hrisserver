/* =========================================================================
   HRIS DESIGN SYSTEM — PERILAKU KOMPONEN (vanilla JS, tanpa dependensi)
   Semua dikaitkan lewat atribut data-*, jadi markup contoh bisa disalin
   apa adanya ke Vue/HTML lain tanpa mengubah JS ini.

   Daftar:
     1. Tema (light/dark)
     2. Popover / dropdown menu
     3. Select (pilih satu, tanpa pencarian)
     4. Combobox (pilih satu, dengan pencarian + keyboard)
     5. Multi-select (pilih banyak, chip, pilih semua)
     6. Drawer & modal
     7. Tab
     8. Tabel (sort, pilih baris, bulk bar)
     9. Toast
   ========================================================================= */

(() => {
  'use strict'

  const $ = (sel, root = document) => root.querySelector(sel)
  const $$ = (sel, root = document) => Array.from(root.querySelectorAll(sel))

  /* ---------------------------------------------------------- 1. TEMA --- */
  const THEME_KEY = 'hris:theme'

  function applyTheme(theme) {
    const dark = theme === 'dark'
    document.documentElement.classList.toggle('dark', dark)
    document.documentElement.dataset.theme = dark ? 'dark' : 'light'
    $$('[data-theme-toggle]').forEach((btn) => {
      btn.setAttribute('aria-pressed', String(dark))
      const icon = $('.bx', btn)
      if (icon) icon.className = dark ? 'bx bx-sun' : 'bx bx-moon'
    })
  }

  function initTheme() {
    const stored = localStorage.getItem(THEME_KEY)
    const dark = stored
      ? stored === 'dark'
      : window.matchMedia('(prefers-color-scheme: dark)').matches
    applyTheme(dark ? 'dark' : 'light')

    document.addEventListener('click', (event) => {
      const btn = event.target.closest('[data-theme-toggle]')
      if (!btn) return
      const next = document.documentElement.classList.contains('dark')
        ? 'light'
        : 'dark'
      localStorage.setItem(THEME_KEY, next)
      applyTheme(next)
    })
  }

  /* ------------------------------------------------- 2. POPOVER/MENU --- */
  function closeAllPopovers(except) {
    $$('.ui-pop.is-open').forEach((pop) => {
      if (pop === except) return
      pop.classList.remove('is-open')
      const trigger = pop.parentElement?.querySelector(
        '[aria-expanded="true"]'
      )
      if (trigger) trigger.setAttribute('aria-expanded', 'false')
    })
  }

  function positionPopover(pop) {
    // Panel diposisikan ulang bila ruang kanan tidak cukup.
    const anchor = pop.parentElement
    if (!anchor) return
    const rect = anchor.getBoundingClientRect()
    const wide = pop.offsetWidth || 240
    pop.classList.toggle(
      'ui-pop--right',
      rect.left + wide > window.innerWidth - 12
    )
  }

  function initPopovers() {
    document.addEventListener('click', (event) => {
      const trigger = event.target.closest('[data-pop-trigger]')
      if (trigger) {
        event.preventDefault()
        // Anchor bisa berupa dropdown menu (data-pop), combobox (data-combo),
        // atau multi-select (data-multi) — semuanya memakai panel .ui-pop.
        const anchor = trigger.closest('[data-pop],[data-combo],[data-multi]')
        const pop = anchor && $('.ui-pop', anchor)
        if (!pop) return
        const willOpen = !pop.classList.contains('is-open')
        closeAllPopovers(pop)
        pop.classList.toggle('is-open', willOpen)
        trigger.setAttribute('aria-expanded', String(willOpen))
        if (willOpen) positionPopover(pop)
        return
      }

      // Klik item menu: tutup kecuali ditandai data-keep-open
      const item = event.target.closest('.ui-menu__item, .ui-menu__label')
      if (item && !item.hasAttribute('data-keep-open')) {
        const pop = item.closest('.ui-pop')
        if (pop) {
          closeAllPopovers()
        }
        return
      }

      if (!event.target.closest('.ui-pop')) closeAllPopovers()
    })

    document.addEventListener('keydown', (event) => {
      if (event.key === 'Escape') {
        closeAllPopovers()
        closeTopLayer()
      }
    })
  }

  /* ------------------------------------------------------- 3. SELECT --- */
  function initSelects() {
    $$('[data-select]').forEach((root) => {
      const label = $('[data-select-label]', root)
      const valueEl = $('[data-select-value]', root)
      const items = $$('[data-value]', root)

      items.forEach((item) => {
        item.addEventListener('click', () => {
          items.forEach((i) => i.classList.remove('is-selected'))
          item.classList.add('is-selected')
          const value = item.dataset.value
          const text = item.dataset.label || item.textContent.trim()
          if (valueEl) valueEl.textContent = value
          if (label) {
            label.textContent = text
            label.classList.remove('is-placeholder')
          }
          root.dataset.selected = value
          closeAllPopovers()
          root.dispatchEvent(
            new CustomEvent('ds:select', { detail: { value, text } })
          )
        })
      })
    })
  }

  /* ----------------------------------------------------- 4. COMBOBOX --- */
  function initComboboxes() {
    $$('[data-combo]').forEach((root) => {
      const trigger = $('[data-pop-trigger]', root)
      const pop = $('.ui-pop', root)
      const search = $('[data-combo-search]', root)
      const labelEl = $('[data-combo-label]', root)
      const valueEl = $('[data-combo-value]', root)
      const options = $$('[data-option]', root)
      const emptyEl = $('[data-combo-empty]', root)
      let activeIndex = -1

      const visible = () =>
        options.filter((o) => !o.hidden && o.style.display !== 'none')

      function setActive(index) {
        const list = visible()
        options.forEach((o) => o.classList.remove('is-active'))
        if (!list.length) {
          activeIndex = -1
          return
        }
        activeIndex = (index + list.length) % list.length
        list[activeIndex].classList.add('is-active')
        list[activeIndex].scrollIntoView({ block: 'nearest' })
      }

      function filter(term) {
        const q = term.trim().toLowerCase()
        let count = 0
        options.forEach((option) => {
          const haystack = (
            option.dataset.label +
            ' ' +
            (option.dataset.meta || '')
          ).toLowerCase()
          const match = !q || haystack.includes(q)
          option.hidden = !match
          if (match) count++
        })
        if (emptyEl) emptyEl.hidden = count > 0
        setActive(0)
      }

      function choose(option) {
        if (!option) return
        options.forEach((o) => o.classList.remove('is-selected'))
        option.classList.add('is-selected')
        if (valueEl) valueEl.value = option.dataset.value
        if (labelEl) {
          labelEl.textContent = option.dataset.label
          labelEl.classList.remove('is-placeholder')
        }
        closeAllPopovers()
        root.dispatchEvent(
          new CustomEvent('ds:select', {
            detail: {
              value: option.dataset.value,
              label: option.dataset.label,
            },
          })
        )
      }

      trigger?.addEventListener('click', () => {
        // buka panel → fokus ke kotak pencarian
        requestAnimationFrame(() => {
          if (search) {
            search.value = ''
            filter('')
            search.focus()
          }
        })
      })

      search?.addEventListener('input', (event) => filter(event.target.value))

      search?.addEventListener('keydown', (event) => {
        const list = visible()
        if (event.key === 'ArrowDown') {
          event.preventDefault()
          setActive(activeIndex + 1)
        } else if (event.key === 'ArrowUp') {
          event.preventDefault()
          setActive(activeIndex - 1)
        } else if (event.key === 'Enter') {
          event.preventDefault()
          choose(list[activeIndex] || list[0])
        } else if (event.key === 'Escape') {
          closeAllPopovers()
          trigger?.focus()
        }
      })

      options.forEach((option) => {
        option.addEventListener('click', () => choose(option))
      })

      const clear = $('[data-combo-clear]', root)
      clear?.addEventListener('click', (event) => {
        event.stopPropagation()
        if (valueEl) valueEl.value = ''
        if (labelEl) {
          labelEl.textContent = labelEl.dataset.placeholder || 'Pilih…'
          labelEl.classList.add('is-placeholder')
        }
        options.forEach((o) => o.classList.remove('is-selected'))
      })
    })
  }

  /* ------------------------------------------------- 5. MULTI-SELECT --- */
  function initMultiSelects() {
    $$('[data-multi]').forEach((root) => {
      const chips = $('[data-multi-chips]', root)
      const options = $$('[data-option]', root)
      const search = $('[data-multi-search]', root)
      const countEl = $('[data-multi-count]', root)
      const emptyEl = $('[data-multi-empty]', root)
      const selectAll = $('[data-multi-all]', root)
      const placeholder = $('[data-multi-placeholder]', root)
      const MAX_CHIPS = 3
      const selected = new Set()

      function render() {
        if (!chips) return
        chips.innerHTML = ''

        if (!selected.size) {
          const ph = document.createElement('span')
          ph.className = 'ui-select-trigger__value is-placeholder'
          ph.textContent = placeholder?.dataset.placeholder || 'Pilih…'
          chips.appendChild(ph)
        } else {
          Array.from(selected)
            .slice(0, MAX_CHIPS)
            .forEach((value) => {
              const option = options.find((o) => o.dataset.value === value)
              const chip = document.createElement('span')
              chip.className = 'ui-chip'
              chip.innerHTML =
                '<span class="ui-chip__label"></span>' +
                '<button type="button" class="ui-chip__x" aria-label="Hapus"><i class="bx bx-x"></i></button>'
              $('.ui-chip__label', chip).textContent =
                option?.dataset.label || value
              $('.ui-chip__x', chip).addEventListener('click', (event) => {
                event.stopPropagation()
                selected.delete(value)
                syncOptions()
                render()
              })
              chips.appendChild(chip)
            })

          if (selected.size > MAX_CHIPS) {
            const more = document.createElement('span')
            more.className = 'ui-multi__more'
            more.textContent = `+${selected.size - MAX_CHIPS}`
            chips.appendChild(more)
          }
        }

        if (countEl) {
          countEl.textContent = `${selected.size} dipilih`
        }

        if (selectAll) {
          selectAll.checked =
            selected.size > 0 && selected.size === options.length
          selectAll.indeterminate =
            selected.size > 0 && selected.size < options.length
        }

        root.dataset.values = Array.from(selected).join(',')
      }

      function syncOptions() {
        options.forEach((option) => {
          const isOn = selected.has(option.dataset.value)
          option.classList.toggle('is-selected', isOn)
          const box = $('input[type="checkbox"]', option)
          if (box) box.checked = isOn
        })
      }

      options.forEach((option) => {
        option.addEventListener('click', (event) => {
          event.preventDefault()
          const value = option.dataset.value
          if (selected.has(value)) selected.delete(value)
          else selected.add(value)
          syncOptions()
          render()
        })
      })

      selectAll?.addEventListener('change', () => {
        selected.clear()
        if (selectAll.checked) {
          options.forEach((o) => selected.add(o.dataset.value))
        }
        syncOptions()
        render()
      })

      search?.addEventListener('input', (event) => {
        const q = event.target.value.trim().toLowerCase()
        let count = 0
        options.forEach((option) => {
          const match =
            !q ||
            (option.dataset.label + ' ' + (option.dataset.meta || ''))
              .toLowerCase()
              .includes(q)
          option.hidden = !match
          if (match) count++
        })
        if (emptyEl) emptyEl.hidden = count > 0
      })

      render()
    })
  }

  /* ------------------------------------------------- 6. DRAWER/MODAL --- */
  let lastFocused = null

  function openLayer(id, kind) {
    const layer = document.getElementById(id)
    if (!layer) return
    lastFocused = document.activeElement
    layer.classList.add('is-open')
    layer.setAttribute('aria-hidden', 'false')
    const scrim = document.querySelector(`[data-scrim="${id}"]`)
    if (scrim) scrim.classList.add('is-open')
    document.body.style.overflow = 'hidden'
    const focusable = layer.querySelector(
      'input:not([type="hidden"]), select, textarea, button, [tabindex]:not([tabindex="-1"])'
    )
    requestAnimationFrame(() => focusable?.focus())
  }

  function closeLayer (layer) {
    layer.classList.remove('is-open')
    layer.setAttribute('aria-hidden', 'true')
    const scrim = document.querySelector(`[data-scrim="${layer.id}"]`)
    if (scrim) scrim.classList.remove('is-open')
    if (!document.querySelector('.ui-drawer.is-open, .ui-modal.is-open')) {
      document.body.style.overflow = ''
    }
    lastFocused?.focus?.()
  }

  function closeTopLayer() {
    const open = $$('.ui-modal.is-open').pop() || $$('.ui-drawer.is-open').pop()
    if (open) closeLayer(open)
  }

  function initLayers() {
    document.addEventListener('click', (event) => {
      const opener = event.target.closest('[data-open]')
      if (opener) {
        event.preventDefault()
        openLayer(opener.dataset.open)
        return
      }
      const closer = event.target.closest('[data-close]')
      if (closer) {
        event.preventDefault()
        const layer = closer.closest('.ui-drawer, .ui-modal')
        if (layer) closeLayer(layer)
        return
      }
      const scrim = event.target.closest('[data-scrim]')
      if (scrim) {
        const layer = document.getElementById(scrim.dataset.scrim)
        if (layer) closeLayer(layer)
      }
    })
  }

  /* ------------------------------------------------------------ 7. TAB --- */
  function initTabs() {
    $$('[data-tabs]').forEach((root) => {
      const tabs = $$('[data-tab]', root)
      // Panel dicari di wadah milik grup tab ini saja — kalau memakai document,
      // grup tab lain akan ikut menyembunyikan panel grup ini.
      const scope =
        root.closest('[data-tab-scope]') || root.parentElement || document
      const panels = $$('[data-panel]', scope)

      function select(key) {
        tabs.forEach((tab) => {
          const on = tab.dataset.tab === key
          tab.setAttribute('aria-selected', String(on))
          tab.tabIndex = on ? 0 : -1
        })
        panels.forEach((panel) => {
          panel.hidden = panel.dataset.panel !== key
        })
      }

      tabs.forEach((tab) => {
        tab.addEventListener('click', () => select(tab.dataset.tab))
        tab.addEventListener('keydown', (event) => {
          const index = tabs.indexOf(tab)
          if (event.key === 'ArrowRight') {
            event.preventDefault()
            const next = tabs[(index + 1) % tabs.length]
            next.focus()
            select(next.dataset.tab)
          } else if (event.key === 'ArrowLeft') {
            event.preventDefault()
            const prev = tabs[(index - 1 + tabs.length) % tabs.length]
            prev.focus()
            select(prev.dataset.tab)
          }
        })
      })

      const initial =
        tabs.find((tab) => tab.getAttribute('aria-selected') === 'true') ||
        tabs[0]
      if (initial) select(initial.dataset.tab)
    })
  }

  /* ---------------------------------------------------------- 8. TABEL --- */
  function initTables() {
    $$('[data-table]').forEach((root) => {
      const table = $('table', root)
      const tbody = $('tbody', root)
      const bulkbar = $('[data-bulkbar]', root)
      const countEl = $('[data-bulk-count]', root)
      const selectAll = $('[data-select-all]', root)

      function syncSelection() {
        const rows = $$('tbody tr[data-row]', table)
        const checked = rows.filter((row) => row.classList.contains('is-selected'))
        if (countEl) countEl.textContent = String(checked.length)
        if (bulkbar) bulkbar.classList.toggle('is-open', checked.length > 0)
        if (selectAll) {
          selectAll.checked = checked.length > 0 && checked.length === rows.length
          selectAll.indeterminate =
            checked.length > 0 && checked.length < rows.length
        }
        const head = $('[data-select-all]', table)
        if (head) head.checked = selectAll ? selectAll.checked : false
      }

      selectAll?.addEventListener('change', () => {
        $$('tbody tr[data-row]', table).forEach((row) => {
          row.classList.toggle('is-selected', selectAll.checked)
          const box = $('input[type="checkbox"]', row)
          if (box) box.checked = selectAll.checked
        })
        syncSelection()
      })

      tbody?.addEventListener('change', (event) => {
        const box = event.target.closest('input[data-row-select]')
        if (!box) return
        const row = box.closest('tr')
        row.classList.toggle('is-selected', box.checked)
        syncSelection()
      })

      tbody?.addEventListener('click', (event) => {
        if (event.target.closest('input, button, a')) return
        const row = event.target.closest('tr[data-row]')
        if (!row) return
        const box = $('input[data-row-select]', row)
        if (box) {
          box.checked = !box.checked
          row.classList.toggle('is-selected', box.checked)
          syncSelection()
        }
      })

      // Sorting
      $$('th[data-sort]', table).forEach((th) => {
        th.classList.add('is-sortable')
        th.addEventListener('click', () => {
          const key = th.dataset.sort
          const current = th.getAttribute('aria-sort')
          const dir = current === 'ascending' ? 'descending' : 'ascending'
          $$('th[data-sort]', table).forEach((other) => {
            if (other !== th) other.removeAttribute('aria-sort')
          })
          th.setAttribute('aria-sort', dir)

          const rows = $$('tbody tr[data-row]', table)
          rows.sort((a, b) => {
            const av = a.dataset[key] ?? ''
            const bv = b.dataset[key] ?? ''
            const an = Number(av)
            const bn = Number(bv)
            const cmp =
              !Number.isNaN(an) && !Number.isNaN(bn) && av !== '' && bv !== ''
                ? an - bn
                : String(av).localeCompare(String(bv), 'id')
            return dir === 'ascending' ? cmp : -cmp
          })
          rows.forEach((row) => tbody.appendChild(row))
        })
      })

      syncSelection()
    })
  }

  /* ---------------------------------------------------------- 9. TOAST --- */
  function toast(message, type = 'info') {
    let stack = $('.ui-toast-stack')
    if (!stack) {
      stack = document.createElement('div')
      stack.className = 'ui-toast-stack'
      stack.setAttribute('role', 'status')
      stack.setAttribute('aria-live', 'polite')
      document.body.appendChild(stack)
    }
    const icon =
      type === 'success' ? 'bx-check-circle' : type === 'danger' ? 'bx-error-circle' : 'bx-info-circle'
    const el = document.createElement('div')
    el.className = `ui-toast${type === 'success' ? ' is-success' : type === 'danger' ? ' is-danger' : ''}`
    el.innerHTML = `<i class="bx ${icon}"></i><div class="ui-toast__body"></div>`
    $('.ui-toast__body', el).textContent = message
    stack.appendChild(el)
    setTimeout(() => {
      el.style.transition = 'opacity 180ms ease, transform 180ms ease'
      el.style.opacity = '0'
      el.style.transform = 'translateY(6px)'
      setTimeout(() => el.remove(), 200)
    }, 2600)
  }

  window.dsToast = toast

  /* Tombol demo yang hanya memunculkan toast */
  function initDemoActions() {
    document.addEventListener('click', (event) => {
      const el = event.target.closest('[data-toast]')
      if (!el) return
      toast(el.dataset.toast, el.dataset.toastType || 'info')
    })
  }

  /* ------------------------------------------------ generator scope UI --- */
  function initGenerateScope() {
    $$('[data-scope-radio]').forEach((radio) => {
      radio.addEventListener('change', () => {
        $$('[data-scope-panel]').forEach((panel) => {
          panel.hidden = panel.dataset.scopePanel !== radio.value
        })
      })
    })

    // Dialog konfirmasi generik
    $$('[data-confirm]').forEach((btn) => {
      btn.addEventListener('click', () => {
        toast(btn.dataset.confirm, 'success')
      })
    })
  }

  /* ------------------------------------------------------------- BOOT --- */
  document.addEventListener('DOMContentLoaded', () => {
    initTheme()
    initPopovers()
    initSelects()
    initComboboxes()
    initMultiSelects()
    initLayers()
    initTabs()
    initTables()
    initDemoActions()
    initGenerateScope()

    // Hanya untuk demo/screenshot: ?scroll=1200 atau #anchor
    const params = new URLSearchParams(location.search)
    if (params.has('scroll')) {
      window.scrollTo(0, Number(params.get('scroll')) || 0)
    }
    if (location.hash.length > 1) {
      const target = document.getElementById(location.hash.slice(1))
      if (target) target.scrollIntoView({ block: 'start' })
    }
    if (params.has('open')) {
      const target = params.get('open')
      if (target === 'dark') {
        document.documentElement.classList.add('dark')
        document.documentElement.dataset.theme = 'dark'
      } else if (target) {
        openLayer(target)
      }
    }
  })
})()
