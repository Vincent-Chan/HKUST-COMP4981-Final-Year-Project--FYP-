"use client"
import { ExerciseSummary } from "@paice/types/exercise";
import { StudentExerciseSummary } from ".";
import { useState, useEffect } from "react";
import { RefreshCw } from 'lucide-react'

export function RandomExercise({ candidates }: { candidates: ExerciseSummary[] }) {
	if (candidates.length == 0) {
		return <div className='flex justify-center items-center bg-white shadow-lg rounded-lg m-2 py-3 text-center text-lg'>
			No unsolved exercises found
		</div>
	}
	const [randomIndex, setRandomIndex] = useState(0)
	useEffect(() => {
		setRandomIndex(Math.floor(Math.random() * candidates.length));
	}, []);

	let exercise = candidates[randomIndex]!
	return (
		<div className="flex grow-0 overflow-clip justify-between mb-4">
			<StudentExerciseSummary exercise={exercise} randomized={true} />
			<button className='shrink-0 h-6 w-6 place-self-center mr-2'>
				<RefreshCw className="stroke-black" onClick={(e) => {
					setRandomIndex(Math.floor(Math.random() * candidates.length))
				}} />
			</button>
		</div>
	)
}