"use client";

import SubmissionSummary from "@paice/types/submission";
import { useState } from "react";
import { CircleCheck, CircleAlert, CircleX } from "lucide-react"

function Submission({ submission, index, highlighted, onClick }: { submission: SubmissionSummary, index: number, highlighted: boolean, onClick: () => void }) {
	let color = 'text-black'
	let icon = <></>
	switch (submission.submission_status) {
		case 'passed':
			color = 'text-green-500'
			icon = <CircleCheck className="stroke-green-500" />
			break
		case 'error':
			color = 'text-orange-400'
			icon = <CircleAlert className="stroke-orange-400" />
			break
		case 'failed':
			color = 'text-red-600'
			icon = <CircleX className="stroke-red-600" />
			break
	}

	return (
		<button className={`flex justify-between text-center shadow-lg m-1 p-2 rounded-lg transition-all duration-150 ease-linear ${highlighted ? "bg-blue-100" : "bg-white"}`} onClick={onClick}>
			<div className='w-40'>Submission {index}</div>
			{/* <div className='w-60'>{new Date(submission.submission_time * 1000).toLocaleString()}</div> */}
			<div className='w-60'>{submission.submission_time}</div>
			<div className={`w-28 grid grid-cols-[1rem_1fr] justify-center ${color}`}>{icon}{submission.submission_status}</div>
		</button >
	)
}

export function Submissions({
	submissions,
	selectedSubmission,
	setSelectedSubmission
}: {
	submissions: SubmissionSummary[],
	selectedSubmission: number,
	setSelectedSubmission: (index: number) => void
}) {
	if (submissions.length === 0) {
		return <div className='text-center text-black'>No submissions</div>
	}

	return (
		<div className='flex flex-col overflow-y-auto'>
			{
				submissions.map((submission, index) => (
					<Submission key={submission.submission_id} submission={submission} index={submissions.length - index} highlighted={index === selectedSubmission} onClick={() => setSelectedSubmission(index)} />
				))
			}
		</div>
	);
}