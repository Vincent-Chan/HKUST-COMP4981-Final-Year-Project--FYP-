import os
from openai import OpenAI
from dotenv import load_dotenv
import time
import argparse
from typing import Optional

def main(args) -> None:
    # connect to the model
    load_dotenv()

    client = OpenAI(
    base_url="https://openrouter.ai/api/v1",
    api_key=os.getenv("OPENROUTER_API_KEY"),
    )
    print("Connection Success")
    
    # read prompt content
    print(f"Using prompt: {args.prompt}")
    with open("../prompts/" + args.prompt, "r") as f:
        prompt: str = f.read()
    
    # perform inference
    start = time.time()

    output: Optional[str] = generate(client, prompt)
    # there is a chance that the output is None (when the quota is reached), so we retry until we get a valid output
    while output is None:
        start = time.time()
        output = generate(client, prompt)
        print("Failed to generate output, retrying...")
        time.sleep(10)

    end = time.time()

    # save output
    prompt_name: str = args.prompt.split('.')[0]
    os.makedirs(f"../outputs/{prompt_name}", exist_ok=True)
    output_file_name: str = f"../outputs/{prompt_name}/{prompt_name}-{int(start)}.txt"
    with (open(output_file_name, "w")) as f:
        f.write(output)
    
    print(f"Output saved to {output_file_name}")
    print(f"Time: {end - start:.2f}s")
    print("Done")


def generate(client, prompt: str) -> Optional[str]:
    completion = client.chat.completions.create(
        model="deepseek/deepseek-chat:free",
        messages=[
            {
                "role": "system",
                "content": prompt
            },
            {
                "role": "user",
                "content": "Generate one question description based on the prompt"
            }
        ]
    )

    if completion.choices is None or (output := completion.choices[0].message.content) == "":
        return None
    
    return output

if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("-p", "--prompt", required=True, help="The name of the file to be used as the prompt")

    args = parser.parse_args()

    main(args)