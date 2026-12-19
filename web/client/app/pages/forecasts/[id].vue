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
const replyingTo = ref('')
const replyBody = ref('')
const roots = computed(() => (comments.value ?? []).filter(comment => !comment.parent_id))
const replies = computed(() => {
  const groups = new Map<string, ForecastComment[]>()
  for (const comment of comments.value ?? []) {
    if (comment.parent_id) {
      const group = groups.get(comment.parent_id) ?? []
      group.push(comment)
      groups.set(comment.parent_id, group)
    }
  }
  return groups
})
function startReply(id: string): void {
  replyingTo.value = id
  replyBody.value = ''
}
async function addReply(): Promise<void> {
  if (!replyingTo.value || !replyBody.value.trim() || busy.value) return
  busy.value = true
  try {
    await api.post(`/forecasts/${id.value}/comments`, { body: replyBody.value, parent_id: replyingTo.value })
    replyingTo.value = ''
    replyBody.value = ''
    await client.invalidateQueries({ queryKey: ['forecast-comments', id.value] })
    await client.invalidateQueries({ queryKey: ['public-forecasts'] })
    toast.success('Reply added')
  } catch {
    toast.error('Could not add reply')
  } finally {
    busy.value = false
  }
}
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
        <article v-for="comment in roots" v-else :key="comment.id" class="flex gap-3 border-t border-border pt-4">
          <LayoutUserlayoutUserAvatar :name="comment.author" :src="comment.avatar" :size="36" />
          <div class="min-w-0 flex-1">
            <p class="text-sm font-semibold">{{ comment.author }} <span class="font-normal text-muted">· {{ forecastDayLabel(comment.created_at) }}</span></p>
            <p class="mt-1 whitespace-pre-wrap break-words text-sm">{{ comment.body }}</p>
            <div class="mt-2 flex gap-3">
              <button v-if="userId" type="button" class="text-xs font-medium text-primary" @click="startReply(comment.id)">Reply</button>
              <button v-if="comment.author_id === userId" type="button" class="text-xs text-muted hover:text-loss" :disabled="busy" @click="removeComment(comment.id)">Delete</button>
            </div>
            <form v-if="replyingTo === comment.id" class="mt-3 space-y-2" @submit.prevent="addReply">
              <textarea v-model="replyBody" class="w-full rounded-xl border border-border bg-bg p-3 text-sm" rows="2" maxlength="2000" required :placeholder="`Reply to ${comment.author}`" />
              <div class="flex gap-2">
                <button class="rounded-lg bg-primary px-3 py-2 text-xs font-semibold text-on-primary disabled:opacity-50" :disabled="busy">Post reply</button>
                <button type="button" class="rounded-lg border border-border px-3 py-2 text-xs" @click="replyingTo = ''">Cancel</button>
              </div>
            </form>
            <div v-if="replies.get(comment.id)?.length" class="mt-3 space-y-3 border-l border-border pl-3">
              <div v-for="reply in replies.get(comment.id)" :key="reply.id" class="flex gap-2">
                <LayoutUserlayoutUserAvatar :name="reply.author" :src="reply.avatar" :size="28" />
                <div class="min-w-0">
                  <p class="text-xs font-semibold">{{ reply.author }} <span class="font-normal text-muted">· {{ forecastDayLabel(reply.created_at) }}</span></p>
                  <p class="mt-1 whitespace-pre-wrap break-words text-sm">{{ reply.body }}</p>
                  <button v-if="reply.author_id === userId" type="button" class="mt-1 text-xs text-muted hover:text-loss" :disabled="busy" @click="removeComment(reply.id)">Delete</button>
                </div>
              </div>
            </div>
          </div>
        </article>
      </section>
    </template>
  </main>
</template>
