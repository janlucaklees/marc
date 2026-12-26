-- Turns `\newpage` into an empty <div class="pagebreak">, which the template's
-- CSS turns into a page break. pandoc reads the marker as a piece of TeX, so
-- the ones in code never get here.

local function is_newpage(el)
  return el.format:match("tex$") and el.text:match("^%s*\\newpage%s*$")
end

local function pagebreak()
  return pandoc.Div({}, pandoc.Attr("", { "pagebreak" }))
end

function RawBlock(el)
  if not el.format:match("tex$") or el.text:gsub("\\newpage", ""):match("%S") then
    return nil
  end
  local breaks = {}
  for _ in el.text:gmatch("\\newpage") do
    table.insert(breaks, pagebreak())
  end
  return breaks
end

-- Directly below a line of text, the marker is part of that paragraph, which
-- is split there.
function Para(el)
  local blocks, part = {}, {}
  local function finish()
    while #part > 0 and part[#part].t:match("Break$") do table.remove(part) end
    if #part > 0 then table.insert(blocks, pandoc.Para(part)) end
    part = {}
  end
  for _, inline in ipairs(el.content) do
    if inline.t == "RawInline" and is_newpage(inline) then
      finish()
      table.insert(blocks, pagebreak())
    elseif #part > 0 or not inline.t:match("Break$") then
      table.insert(part, inline)
    end
  end
  if #blocks == 0 then return nil end
  finish()
  return blocks
end
