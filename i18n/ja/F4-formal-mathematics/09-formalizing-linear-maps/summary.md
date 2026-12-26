---
title: 概要
---

- 形式化 (@def:fla-formalization) には、チェッカーが受け入れる定義、形式的なステートメント、および証明が保持されます。チェッカーは間違った証明を見つけますが、間違った定義や間違ったステートメントを見つけるのは人間の読者だけなので、各形式的なステートメントは、それが形式化する A1 のステートメントの隣にあります。
- まず計画を立てます。ステートメントをリストし、どの証明がどのステートメントを使用するかをグラフに描き、何を構築するか、Mathlib から何を取得するかを選択します。 `[FiniteDimensional K V]` などの仮説が欠落しているとステートメントは偽になります。また、`sorry` を使用すると、証明の前にステートメントをチェックできます。
- 独自の構造体 `LinMap` (@def:fla-linmap) は機能と 2 つの法則を保持します。証明が `rfl` である `Equiv` による Mathlib の `V →ₗ[K] W` に相当します。
- カーネルとイメージ (@def:fla-kernel、@def:fla-image) は部分空間 (@thm:fla-kernel-image-subspaces) であり、`LinearMap.ker` と `LinearMap.range` に一致します。マップは、カーネルがゼロ (@thm:fla-kernel-injective) の場合にのみ単射的になります。
- `Matrix` は 2 つのインデックスの関数であり、`#eval` は小さな行列を使用して計算します。 `Fin n → K` から `Fin m → K` までの各線形マップは、行列とベクトルの積 (@thm:fla-matrix-of-map) であり、合成の行列は積になります。
- A1、第 5 章の次元理論は Mathlib から来ています: `Module.finrank`、基数、部分空間の補数。 `finrank` は無限次元の空間の `0` です。
- ランク帰無定理 (@thm:fla-rank-nullity) には、カーネルの補数を使用した A1 に続く証明と、商を含む 5 行の証明があります。公理 `propext`、`Classical.choice`、および `Quot.sound` のみを使用します。
- 帰結は数行で続きます。有限次元の空間の演算子は、それが全射的である場合には正確に単射的であり (@cor:fla-injective-iff-surjective)、2 つの空間は同じ次元を持つ場合には正確に同型です (@thm:fla-isomorphic-iff-dimension)。
