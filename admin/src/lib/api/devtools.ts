export interface ApiEndpoint {
  method: string;
  path: string;
  description: string;
  category: string;
  operation?: string;
  graphql: boolean;
  mutation: boolean;
}
export interface RequestLog {
  id: number;
  method: string;
  path: string;
  status: number;
  duration: number;
  timestamp: string;
}
export function pretty(value: unknown): string {
  return JSON.stringify(value, null, 2);
}
export function parameters(path: string): string[] {
  return [...path.matchAll(/\{(\w+)\}/g)].map((match) => match[1]);
}
export function graphExample(
  endpoint: ApiEndpoint,
  space: string,
  collection: string,
) {
  const values: Record<string, unknown> = {};
  const declarations: string[] = [];
  const args: string[] = [];
  for (const name of parameters(endpoint.path)) {
    declarations.push(`$${name}: String!`);
    args.push(`${name}: $${name}`);
    values[name] =
      name === "space" ? space : name === "collection" ? collection : "";
  }
  declarations.push("$query: JSON");
  args.push("query: $query");
  values.query = {};
  if (endpoint.method !== "GET") {
    declarations.push("$input: JSON");
    args.push("input: $input");
    values.input = {};
  }
  return {
    query: `${endpoint.mutation ? "mutation" : "query"} Request(${declarations.join(", ")}) {\n  ${endpoint.operation}(${args.join(", ")}) {\n    status\n    body\n  }\n}`,
    variables: pretty(values),
  };
}
// A request runner must never send credentials to an arbitrary URL pasted into the editor.
export function localApiUrl(value: string): URL {
  if (!value.startsWith("/") || value.startsWith("//") || /[{}\\]/.test(value))
    throw new Error("Enter a local API path and replace every {parameter}.");
  const url = new URL(value, location.origin);
  if (
    url.origin !== location.origin ||
    !(
      url.pathname.startsWith("/api/v1/") ||
      url.pathname.startsWith("/uploads/") ||
      url.pathname === "/health"
    )
  )
    throw new Error("Use a path under /api/v1/, /uploads/, or /health.");
  return url;
}
