This is a folder to simulate the minio bucket structure so that it can be more easy to perform API testing against minio.

Usage:
1. Make all your folders(as buckets) and files inside `./root` (`minio_sync/root`), for example, the basic buckets are `./root/exercise` and `./root/submission`.
2. `pip install minio`
3. `make simulate`
4. `python minio_simulate.py`