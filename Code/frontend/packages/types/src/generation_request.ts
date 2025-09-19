export interface GenerationRequest {
    requests: GenerationRequestRound1[]
}

export interface GenerationRequestRound1 {
    amount: number,
    difficulty: string,
    topic_id: number
}