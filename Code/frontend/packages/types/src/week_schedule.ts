import { WeekTopicCreate, WeekTopicDelete, WeekTopicSummaryInstructor, WeekTopicSummaryStudent } from "./topic"

export interface WeekScheduleSummaryInstructor {
    topics: WeekTopicSummaryInstructor[],
    week_no: number,
}

export interface WeekScheduleUpdate {
    delete: WeekTopicDelete[],
    new: WeekScheduleCreate[],
}

export interface WeekScheduleCreate {
    topics: WeekTopicCreate[],
    week_no: number
}

export interface WeekScheduleSummaryStudent {
    topics: WeekTopicSummaryStudent[],
    week_no: number,
}