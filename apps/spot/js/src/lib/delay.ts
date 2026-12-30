export function delay(ms: number): Promise<null> {
  const { promise, resolve } = Promise.withResolvers<null>();

  setTimeout(() => {
    resolve(null);
  }, ms);

  return promise;
}
