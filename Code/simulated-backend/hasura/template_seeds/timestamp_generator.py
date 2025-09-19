from datetime import datetime
import argparse
import random

def generate_timestamp():
    return str(datetime.now()) + "+00"

if __name__ == "__main__":
    parser = argparse.ArgumentParser(description='Generate a timestamp')
    parser.add_argument('-n', type=int, default=1, help='Number of timestamps to generate')
    parser.add_argument('-r', '--random', action='store_true', default=False, help='randomize the order of generated timestamps')
    args = parser.parse_args()

    # generate timestamps
    result = []
    for i in range(args.n):
        result.append(generate_timestamp())

    # shuffle the order if needed
    if args.random:
        random.shuffle(result)

    # write the result
    with open('timestamps.txt', 'w') as f:
        f.write('\n'.join(result))

    