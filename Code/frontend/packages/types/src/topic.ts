export interface WeekTopicSummaryInstructor {
    draft_exercise_count: number,
    id: number,
    name: string,
    pass_rate?: number,
    published_exercise_count: number,
}

export interface WeekTopicSummaryStudent {
    id: number,
    name: string,
}

export interface WeekTopicDelete {
    id: number,
    name: string
}

export interface WeekTopicCreate {
    id: number,
    name: string
}