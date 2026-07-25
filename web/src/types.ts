export type Locale = 'en' | 'zh-CN'
export type Role = 'super' | 'admin' | 'reviewer' | 'member'
export type TaskStatus =
  | 'pending_review'
  | 'revision_needed'
  | 'scheduled'
  | 'open'
  | 'claimed'
  | 'waiting_review'
  | 'submission_fix'
  | 'completed'
  | 'voided'

export interface User {
  id: string
  username: string
  display_name: string
  email: string
  department: string
  role: Role
  must_change_password: boolean
  active: boolean
  created_at: string
  updated_at: string
}

export interface Task {
  id: string
  code: string
  title: string
  description: string
  points: number
  department: string
  status: TaskStatus
  assignee_id?: string
  assignee_username?: string
  assignee_name?: string
  feedback?: string
  material_name?: string
  has_material: boolean
  audit_comment?: string
  scheduled_at?: string
  claim_deadline?: string
  week_key: string
  created_by_id: string
  created_by_name: string
  created_at: string
  updated_at: string
  preference_count: number
}

export interface TaskEvent {
  id: string
  actor_name?: string
  event_type: string
  from_status?: TaskStatus
  to_status?: TaskStatus
  comment?: string
  created_at: string
}

export interface TaskPage {
  items: Task[]
  total: number
  page: number
  page_size: number
  total_pages: number
}

export interface DashboardStats {
  open: number
  claimed: number
  waiting_review: number
  completed_week: number
}

export interface Preference {
  id: string
  user_id: string
  username: string
  display_name: string
  task_id: string
  task_code: string
  task_title: string
  week_key: string
  rank: number
}

export interface PublicSettings {
  enabled: boolean
  password_required: boolean
  max_preferences: number
}

export interface AppMeta {
  name: string
  version: string
  commit: string
  build_time: string
  license: string
  open_source: boolean
  locales: Locale[]
  demo_mode: boolean
  max_upload_mb: number
}
