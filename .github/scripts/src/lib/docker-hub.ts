import { type AppConfig, DOCKER_HUB_USERNAME } from "./consts";

export async function imageTagExists({ dockerRepository }: AppConfig, tag: string) {
  const res = await fetch(
    `https://hub.docker.com/v2/namespaces/${DOCKER_HUB_USERNAME}/repositories/${dockerRepository}/tags/${encodeURIComponent(tag)}`,
  );

  if (res.status === 404) {
    return false;
  }
  if (!res.ok) {
    throw new Error(
      `Docker Hub returned ${res.status} while looking up ${dockerRepository}:${tag}`,
    );
  }
  return true;
}
