#!/usr/bin/env bash
# 把模板渲染为可直接构建的项目（#7）。
#
# 用法：
#   scripts/render.sh <输出目录>     # 渲染到新目录（CI 与「方式A」用）
#   cd <模板副本> && scripts/render.sh .   # 在已复制的副本内就地渲染（「方式B」用）
#
# 变量（env 覆盖；默认值取 scaffold.yaml / TEMPLATE_README.md）：
#   PROJECT_NAME MODULE_NAME DESCRIPTION AUTHOR SERVER_PORT DB_NAME ENABLE_REDIS
#
# 本脚本是渲染规则单源：TEMPLATE_README.md 的「方式2」与 .github/workflows/ci.yml 都调用它，
# 不再各自维护一份 sed 列表。渲染后残留未替换占位符即失败（exit 1）。
set -euo pipefail

if [ $# -lt 1 ] || [ -z "${1:-}" ]; then
  echo "用法: scripts/render.sh <输出目录>" >&2
  exit 2
fi

SRC="$(cd "$(dirname "$0")/.." && pwd)"
OUT_ARG="$1"
PARENT_ABS="$(cd "$(dirname "$OUT_ARG")" 2>/dev/null && pwd)" || {
  echo "父目录不存在: $(dirname "$OUT_ARG")" >&2
  exit 2
}
OUT_ABS="$PARENT_ABS/$(basename "$OUT_ARG")"
if [ "$OUT_ABS" = "$PARENT_ABS/." ]; then OUT_ABS="$PARENT_ABS"; fi

case "$OUT_ABS" in
  "$SRC")
    IN_PLACE=1 ;;     # 模板副本内就地渲染（副本已不含 .git，无需再拷贝）
  "$SRC"/*)
    echo "拒绝：输出目录位于模板源树内: $OUT_ABS" >&2
    exit 2 ;;
  *)
    IN_PLACE=0 ;;
esac

PROJECT_NAME="${PROJECT_NAME:-my-service}"
MODULE_NAME="${MODULE_NAME:-github.com/example/my-service}"
DESCRIPTION="${DESCRIPTION:-A Hertz microservice with oekit}"
AUTHOR="${AUTHOR:-张三}"
SERVER_PORT="${SERVER_PORT:-8888}"
DB_NAME="${DB_NAME:-my_service}"
ENABLE_REDIS="${ENABLE_REDIS:-false}"

if [ "$IN_PLACE" -eq 0 ]; then
  rm -rf "$OUT_ABS"
  mkdir -p "$OUT_ABS"
  tar -C "$SRC" --exclude=.git -cf - . | tar -C "$OUT_ABS" -xf -
fi

esc() { printf '%s' "$1" | sed -e 's/[\\&|]/\\&/g'; }
P="$(esc "$PROJECT_NAME")"
M="$(esc "$MODULE_NAME")"
D="$(esc "$DESCRIPTION")"
A="$(esc "$AUTHOR")"
S="$(esc "$SERVER_PORT")"
DB="$(esc "$DB_NAME")"

# 1) configs/config.yaml 的 `{{- if .enable_redis}}` 条件段：
#    默认 enable_redis=false ⇒ 整段（含 redis 配置）去掉；true ⇒ 保留段内容、只删指令行。
#    两种结果都是合法 YAML，不残留模板指令。
cfg="$OUT_ABS/configs/config.yaml"
if [ -f "$cfg" ]; then
  if [ "$ENABLE_REDIS" = "true" ]; then
    sed -e '/{{- if \.enable_redis}}/d' -e '/{{- end}}/d' "$cfg" > "$cfg.tmp"
  else
    sed -e '/{{- if \.enable_redis}}/,/{{- end}}/d' "$cfg" > "$cfg.tmp"
  fi
  mv "$cfg.tmp" "$cfg"
fi

# 2) 变量替换：按文件内容找占位符，不限扩展名（含 scripts/*.sh、configs/*.yaml、go.mod）。
while IFS= read -r f; do
  [ -n "$f" ] || continue
  sed \
    -e "s|{{\.project_name}}|$P|g" \
    -e "s|{{\.module_name}}|$M|g" \
    -e "s|{{\.description}}|$D|g" \
    -e "s|{{\.author}}|$A|g" \
    -e "s|{{\.server_port}}|$S|g" \
    -e "s|{{\.db_name}}|$DB|g" \
    "$f" > "$f.tmp"
  mv "$f.tmp" "$f"
done < <(grep -rlI '{{\.' "$OUT_ABS" || true)

# 3) 残留占位符即红：渲染产物必须自洽（go.mod 可解析、config.yaml 可加载）。
leftover="$(grep -rnI '{{\.' "$OUT_ABS" || true)"
if [ -n "$leftover" ]; then
  echo "渲染后仍有未替换占位符:" >&2
  echo "$leftover" >&2
  exit 1
fi

echo "已渲染模板 → ${OUT_ABS}（project=${PROJECT_NAME} module=${MODULE_NAME} port=${SERVER_PORT} redis=${ENABLE_REDIS}）"
