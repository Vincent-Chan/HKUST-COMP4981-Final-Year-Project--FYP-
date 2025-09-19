"use client"
import SubmissionSummary from "@paice/types/submission"
// import Link from 'next/link'
import Paice from '@paice/services/client'
import { Submissions } from './csr'
import useSWR from 'swr'
import { useState } from 'react'



export default function SubmissionList({
	submissions,
	selectedSubmission,
	setSelectedSubmission
}: {
	submissions: SubmissionSummary[],
	selectedSubmission: number,
	setSelectedSubmission: (index: number) => void
}) {
	return (
		<div className='flex flex-col grow'>
			<div className='flex justify-between text-gray-500 text-center mx-1 px-2'>
				<div className='w-40'>Version</div>
				<div className='w-60'>Submission Time</div>
				<div className='w-28'>Status</div>
			</div>
			<Submissions submissions={submissions} selectedSubmission={selectedSubmission} setSelectedSubmission={setSelectedSubmission} />
		</div>
	)
}