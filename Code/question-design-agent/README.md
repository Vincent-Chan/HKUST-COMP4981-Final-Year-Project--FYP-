# question-design-agent

File structure:
```bash
.
├── README.md
├── outputs
├── prompts
└── src
    └── prompt_engineer.py
└── .env
└── requirements.txt
```

`prompts` stores all the tested system prompts, while `outputs` stores the model output of all attempts for all the propmts. 

The output file name has the format `<prompt>-<timestamp>.txt`.

You can delete those output files which are meaningless, e.g. those being used just during prompt engineering process of a specific prompt which has already finished, so that the folder won't be too messy.

# Usage
Please first include the key `OPENROUTER_API_KEY` in `.env`.
e.g.
```
OPENROUTER_API_KEY=<API_KEY>
```

You can first include your system prompt in `prompts`, e.g.
create a `prompt1.txt`
```
This is a testing SYSTEM prompt
You can specify multi-line contents
```

Then, you can run the python script by
```
python prompt_engineer.py -p <prompt>
```
e.g.
```
python prompt_engineer.py -p prompt1.txt
```

An example output file is `outputs/prompt1-1740492825.txt`