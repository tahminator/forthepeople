import type { paths } from "@app/api-schema";
import createFetchClient from "openapi-fetch";
import createClient from "openapi-react-query";

export const fetchClient = createFetchClient<paths>({ credentials: "same-origin" });

export const $api = createClient(fetchClient);
