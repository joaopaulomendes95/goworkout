export interface BackendUser {
	id: number;
	username: string;
	email: string;
	bio?: string;
}

export interface Project {
	id: number;
	user_id: number;
	name: string;
	color: string;
	created_at?: string;
	updated_at?: string;
}

export interface Label {
	id: number;
	user_id: number;
	name: string;
	color: string;
	created_at?: string;
	updated_at?: string;
}

export type TaskStatus = 'todo' | 'doing' | 'done';
export type TaskPriority = 'low' | 'medium' | 'high';
export type TaskRecurrence = 'none' | 'daily' | 'weekly' | 'monthly';

export interface Task {
	id: number;
	user_id: number;
	project_id: number | null;
	title: string;
	description: string;
	status: TaskStatus;
	priority: TaskPriority;
	due_date: string | null;
	recurrence: TaskRecurrence;
	completed_at: string | null;
	created_at: string;
	updated_at: string;
	label_ids: number[];
}
