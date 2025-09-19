export default function SubmissionBar() {
	return (
		<div className='flex h-12 justify-between my-4 mx-2'>
			<button className="rounded-lg border border-gray-400 bg-fuchsia-300/30 place-content-center px-4 my-2">View Solution</button>
			<div className='flex justify-between gap-4'>
				<button className="rounded-lg border border-gray-400 bg-gray-400/50 place-content-center px-4 my-2">Test</button>
				<button className="rounded-lg border border-gray-400 bg-lime-400/50 place-content-center px-4 my-2">Submit</button>
			</div>
			<button className="rounded-lg border border-gray-400 bg-fuchsia-300/30 place-content-center px-4 my-2">??????</button>
		</div>
	)
}