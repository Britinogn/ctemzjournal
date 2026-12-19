<script setup lang="ts">
import { useQuery, useQueryClient } from '@tanstack/vue-query'
import type { SupabaseClient } from '@supabase/supabase-js'
import { toast } from 'vue-sonner'
import type { ForecastComment, PublicForecast } from '~/types/forecast'
import { forecastDayLabel } from '~/utils/forecastDates'

definePageMeta({ layout: 'public' })
const api = useApi()
const route = useRoute()
const client = useQueryClient()
const { $supabase } = useNuxtApp() as unknown as { $supabase: SupabaseClient }
const userId = ref('')
const id = computed(() => String(route.params.id))
const { data: forecast, isPending, isError } = useQuery({
  queryKey: computed(() => ['public-forecasts', 'detail', id.value]),
  queryFn: () => api.get<PublicForecast>(`/public/forecasts/${encodeURIComponent(id.value)}`),
})
const { data: comments, isPending: loadingComments, isError: commentError } = useQuery({
  queryKey: computed(() => ['forecast-comments', id.value]),
  queryFn: () => api.get<ForecastComment[]>(`/public/forecasts/${encodeURIComponent(id.value)}/comments`),
  enabled: computed(() => !!forecast.value),
})
onMounted(async () => {
  const { data } = await $supabase.auth.getSession()
  userId.value = data.session?.user.id ?? ''
})
const body = ref('')
const busy = ref(false)
async function addComment(): Promise<void> {
  if (!body.value.trim() || busy.value) return
  busy.value = true
  try {
    await api.post(`/forecasts/${id.value}/comments`, { body: body.value })
    body.value = ''
    await client.invalidateQueries({ queryKey: ['forecast-comments', id.value] })
    await client.invalidateQueries({ queryKey: ['public-forecasts'] })
    toast.success('Comment added')
  } catch {
    toast.error('Could not add comment')
  } finally {
    busy.value = false
  }
}
async function removeComment(commentId: string): Promise<void> {
  if (busy.value || !window.confirm('Delete this comment?')) return
  busy.value = true
  try {
    await api.del(`/forecasts/${id.value}/comments/${commentId}`)
    await client.invalidateQueries({ queryKey: ['forecast-comments', id.value] })
    await client.invalidateQueries({ queryKey: ['public-forecasts'] })
    toast.success('Comment deleted')
  } catch {
    toast.error('Could not delete comment')
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <main class="mx-auto w-full max-w-4xl space-y-5 px-4 pb-16 pt-10 md:px-6">
    <NuxtLink to="/forecasts" class="text-sm font-medium text-primary">← All forecasts</NuxtLink>
    <p v-if="isPending" class="text-sm text-muted">Loading forecast…</p>
    <p v-else-if="isError || !forecast" class="text-sm text-muted">This forecast is unavailable.</p>
    <template v-else>
      <ForecastsForecastCard :forecast="forecast" detail />
      <section id="comments" class="space-y-4 rounded-2xl border border-border bg-surface p-4 md:p-6">
        <h2 class="text-lg font-bold">Comments</h2>
        <form v-if="userId" class="space-y-2" @submit.prevent="addComment">
          <textarea v-model="body" class="w-full rounded-xl border border-border bg-bg p-3 text-sm" rows="3" maxlength="2000" required placeholder="Write a comment" />
          <button class="rounded-xl bg-primary px-4 py-2 text-sm font-semibold text-on-primary disabled:opacity-50" :disabled="busy">Post comment</button>
        </form>
        <p v-else class="text-sm text-muted"><NuxtLink to="/auth/login" class="font-semibold text-primary">Sign in</NuxtLink> to comment.</p>
        <p v-if="loadingComments" class="text-sm text-muted">Loading comments…</p>
        <p v-else-if="commentError" class="text-sm text-muted">Could not load comments.</p>
        <p v-else-if="!comments?.length" class="text-sm text-muted">No comments yet.</p>
        <article v-for="comment in comments ?? []" v-else :key="comment.id" class="flex gap-3 border-t border-border pt-4">
          <LayoutUserlayoutUserAvatar :name="comment.author" :src="comment.avatar" :size="36" />
          <div class="min-w-0 flex-1">
            <p class="text-sm font-semibold">{{ comment.author }} <span class="font-normal text-muted">· {{ forecastDayLabel(comment.created_at) }}</span></p>
            <p class="mt-1 whitespace-pre-wrap break-words text-sm">{{ comment.body }}</p>
            <button v-if="comment.author_id === userId" class="mt-2 text-xs text-muted hover:text-loss" :disabled="busy" @click="removeComment(comment.id)">Delete</button>
          </div>
        </article>
      </section>
    </template>
  </main>
</template>
