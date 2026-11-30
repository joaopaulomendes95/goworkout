export interface BackendUser {
	id: number;
	username: string;
	email: string;
	bio?: string;
}

export interface BackendWorkoutEntry {
	id?: number;
	exercise_name: string;
	sets: number;
	reps?: number | null;
	duration_seconds?: number | null;
	weight?: number | null;
	notes: string;
	order_index: number;
}

export interface BackendWorkout {
	id: number;
	user_id: number;
	title: string;
	description: string;
	duration_minutes: number;
	calories_burned: number;
	entries: BackendWorkoutEntry[];
}

/** One entry row while it is being edited; `key` gives it a stable identity in the list. */
export type DraftEntry = Partial<BackendWorkoutEntry> & { key: number };

/** One entry as the remote form submits it: strings straight from the inputs. */
export type RemoteFormEntry = {
	exercise_name: string;
	sets: number;
	reps: number;
	duration_seconds: number;
	weight: number;
	notes: string;
};
