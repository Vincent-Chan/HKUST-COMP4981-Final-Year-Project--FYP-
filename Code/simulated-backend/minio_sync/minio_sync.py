import minio
import glob
import os
import yaml

def minio_sync() -> None:
    yaml_path: str = os.path.abspath(os.path.join(os.path.dirname(__file__), "../config.yml"))
    with open(yaml_path, "r") as file:
        config = yaml.safe_load(file)
    endpoint: str = config["minio"]["endpoint"]
    access_key: str = config["minio"]["access_key"]
    secret_key: str = config["minio"]["secret_key"]

    client = minio.Minio(
        endpoint=endpoint,
        access_key=access_key,
        secret_key=secret_key,
        secure=False
    )
    print("Minio client created with the following configuration:")
    print(f"Endpoint: {endpoint}")
    print(f"Access Key: {access_key}")
    print(f"Secret Key: {secret_key}")

    # remove all buckets, inner buckets and any files in them
    for bucket in client.list_buckets():
        print(f"Removing bucket: {bucket.name}")
        objects = client.list_objects_v2(bucket.name, recursive=True)
        for obj in objects:
            print(f"Removing object: {obj.object_name}")
            client.remove_object(bucket.name, obj.object_name)
        client.remove_bucket(bucket.name)
        
    # make all root buckets
    root_path: str = os.path.abspath(os.path.join(os.path.dirname(__file__), "root"))
    for bucket in os.listdir(root_path):
        print(f"Creating bucket: {bucket}")
        if not client.bucket_exists(bucket):
            client.make_bucket(bucket)
    print("All root buckets created")
    # sync all files recursively use glob
    for bucket in os.listdir(root_path):
        bucket_path: str = os.path.join(root_path, bucket)
        for file in glob.glob(f"{bucket_path}/**", recursive=True):
            if os.path.isfile(file):
                file_name: str = os.path.relpath(file, bucket_path)
                print(f"Uploading file: {file_name} to bucket: {bucket}")
                client.fput_object(bucket, file_name, file)
        print(f"All files uploaded to bucket: {bucket}")
    print("All files uploaded to minio")
    print("Minio sync completed")

    
if __name__ == "__main__":
    minio_sync()
    