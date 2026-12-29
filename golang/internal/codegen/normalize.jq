# Prepares a Bunny OpenAPI spec for oapi-codegen, which would otherwise generate types that
# are awkward to use or that fail to decode what the API really sends.

# Only the schemas are generated. The client methods are written by hand.
.paths = {}
| walk(
  if type != "object" then .
  else
    # A one-entry oneOf is only a described or nullable $ref, not a union.
    (if (.oneOf | type) == "array" and (.oneOf | length) == 1
     then . + .oneOf[0] | del(.oneOf) else . end)
    # Bunny's specs drift, so every field is optional.
    | (if (.required | type) == "array" then del(.required) else . end)
    # Dates stay strings: Bunny sends some without the time zone that time.Time needs.
    | (if .type == "string" then del(.format) else . end)
    # Widest number types, so no value is out of range.
    | (if .type == "integer" then .format = "int64" else . end)
    | (if .type == "number" then .format = "double" else . end)
    # Slices and maps omit nil but still send [] and {}, which clears a list.
    | (if .type == "array" or (.type == "object" and has("additionalProperties"))
       then . + {"x-go-type-skip-optional-pointer": true, "x-omitempty": false, "x-omitzero": true}
       else . end)
    | (if (.properties | type) == "object" then
         # Fields beyond the listed ones are ignored, so they need no custom decoder.
         del(.additionalProperties, .["x-go-type-skip-optional-pointer"], .["x-omitempty"], .["x-omitzero"])
         # Unset fields are never sent: a null would reset a setting.
         | .properties |= map_values(
             if type == "object" and (has("x-omitempty") | not) then .["x-omitempty"] = true else . end)
       else . end)
  end
)
