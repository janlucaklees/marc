-- Turns the marker that preprocess.go puts in place of `\newpage` into an
-- empty <div class="pagebreak">, which the template's CSS turns into a page
-- break. In code the marker becomes `\newpage` again.

local MARKER = "marcPageBreakMarker"

local function is_marker(inline)
  return inline.t == "Str" and (inline.text == MARKER or inline.text == MARKER .. "{}")
end

local function restore(el)
  local text, count = el.text:gsub(MARKER, "\\newpage")
  if count > 0 then
    el.text = text
    return el
  end
end

-- The marker can be part of a paragraph, which is split there.
local function split(new_block)
  return function(el)
    local blocks, part, found = {}, {}, false
    local function finish()
      while #part > 0 and part[#part].t:match("Break$") do
        table.remove(part)
      end
      if #part > 0 then
        table.insert(blocks, new_block(part))
      end
      part = {}
    end
    for _, inline in ipairs(el.content) do
      if is_marker(inline) then
        found = true
        finish()
        table.insert(blocks, pandoc.Div({}, pandoc.Attr("", { "pagebreak" })))
      elseif #part > 0 or not inline.t:match("Break$") then
        table.insert(part, inline)
      end
    end
    if found then
      finish()
      return blocks
    end
  end
end

return {
  {
    Para = split(pandoc.Para),
    Plain = split(pandoc.Plain),
    Code = restore,
    CodeBlock = restore,
    Math = restore,
    RawInline = restore,
    RawBlock = restore,
  },
  -- Where no page can break, such as in a heading, nothing is left of it.
  {
    Str = function(el)
      if is_marker(el) then
        return {}
      end
    end,
  },
}
