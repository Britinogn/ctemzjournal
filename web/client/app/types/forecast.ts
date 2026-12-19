export type ForecastDirection = 'bullish' | 'bearish' | 'uncertain'
export type ForecastOutcome = 'matched' | 'invalidated' | 'mixed'

export interface Forecast {
  id: string
  title: string
  pair: string
  direction: ForecastDirection
  timeframe: string
  reasoning: string
  confirmation: string
  invalidation: string
  expires_at: string
  is_public: boolean
  moderation_status: 'visible' | 'hidden' | 'deleted'
  published_at: string | null
  outcome: ForecastOutcome | null
  review_notes: string
  reviewed_at: string | null
  created_at: string
  status: 'active' | 'awaiting_review' | 'reviewed'
}

export interface PublicForecast {
  id: string
  title: string
  pair: string
  direction: ForecastDirection
  timeframe: string
  reasoning: string
  confirmation: string
  invalidation: string
  expires_at: string
  published_at: string | null
  publisher: string
  avatar: string
  images: string[]
  comment_count: number
}

export interface ForecastComment {
  id: string
  parent_id: string | null
  author_id: string
  author: string
  avatar: string
  body: string
  created_at: string
}

export interface ForecastImage {
  public_id: string
  url: string
}
