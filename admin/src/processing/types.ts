export type ProcessingKind = "MEDIA" | "INTRO_ANALYSIS";

export type ProcessingStatus = "PENDING" | "RUNNING" | "COMPLETED" | "FAILED";

export type ProcessingStage =
  | "QUEUED"
  | "PROBING_SOURCE"
  | "CAPTURING_ARTWORK"
  | "GENERATING_PREVIEWS"
  | "COMPOSING_SPRITES"
  | "UPLOADING_SPRITES"
  | "UPLOADING_MANIFEST"
  | "SAVING"
  | "LOADING_EPISODES"
  | "EXTRACTING_HEAD_AUDIO"
  | "EXTRACTING_TAIL_AUDIO"
  | "ANALYZING_EPISODE"
  | "COMPARING_EPISODES"
  | "APPLYING_RESULTS"
  | "COMPLETED"
  | "PARTIAL"
  | "FAILED";

export interface ProcessingItem {
  id: string;
  kind: ProcessingKind;
  job_type: string;
  status: ProcessingStatus;
  stage: ProcessingStage | string;
  message: string;
  entity_type: string;
  entity_id: string;
  season_id: string;
  episode_id: string;
  title: string;
  progress_percent: number;
  units_completed: number;
  units_total: number | null;
  current_item: string;
  current_index: number;
  total_items: number;
  processed_seconds: number;
  total_seconds: number | null;
  estimated_remaining: number | null;
  queue_position: number | null;
  requested_at: string;
  started_at: string | null;
  updated_at: string;
  completed_at: string | null;
  heartbeat_at: string | null;
  lease_expires_at: string | null;
  retryable: boolean;
  safe_error: string;
}

export interface ProcessingSummary {
  active: ProcessingItem[];
  recent: ProcessingItem[];
  queued_count: number;
  running_count: number;
  failed_count: number;
  last_worker_heartbeat: string | null;
  worker_available: boolean;
}

export type ProcessingEventType =
  | "processing.updated"
  | "processing.completed"
  | "processing.failed"
  | "worker.heartbeat";

export interface ProcessingEvent {
  type: ProcessingEventType;
  item: ProcessingItem;
}
