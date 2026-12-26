---
title: 概要
---

- セット `s : Set α` は、タイプ `α` (@def:sfq-set-as-predicate) の述語であり、`x ∈ s` は、`x` の述語です。 `ext`、次に `rintro` と匿名コンストラクター、または `simp` と `tauto` を使用してセットの同一性を証明します。
- イメージ `f '' s` とプリイメージ `f ⁻¹' t` は、`∃` と `f x` のメンバーシップによって定義されたセットです。パターン `⟨x, hx, rfl⟩` は、イメージ (@thm:sfq-image-preimage) 内のメンバーシップを分解して構築します。
- `Function.Injective`、`Function.Surjective`、`Function.Bijective` は命題です。 `Equiv` (@def:sfq-equiv) はデータです: マップ、その逆、および 2 つの証明。全単射写像では、`Classical.choice` (@thm:sfq-bijective-equiv) のみで `Equiv` が得られ、結果は `noncomputable` になります。
- `Finset` (@def:sfq-finset) は繰り返しのないマルチセットであり、マルチセットはリストの商です。 Finset は計算を行い、合計、サイズ、および鳩の巣原理 (@prop:sfq-pigeonhole) を運びます。 `Fintype` はすべての項のフィンセットを持つ型であり、`Set.Finite` は命題です。
- セットは強制法 `↥s` によって型になり、その項は値とメンバーシップの証明のペアになります。 `Set.InjOn` および `Set.MapsTo` を含むセットのプロパティを状態にし、タイプが必要な場合はサブタイプを使用します。
- setoid (@def:sfq-setoid) は、`Quotient.mk` および `Quotient.sound` を含む商タイプ (@def:sfq-quotient-type) を与えます。商に関する関数はリフト (@def:sfq-quotient-lift) であり、Leanはそれが明確に定義されていることの証明を求めます。リフトは、クラス (@thm:sfq-lift) の値を持つ唯一のマップです。
- 関数拡張性 (@def:sfq-funext) は、`Quot.sound` (@prop:sfq-funext-from-quot) から証明されたLeanの定理です。命題拡張性 (@def:sfq-propext) は公理 `propext` です。 `Set.ext` は両方を使用します。
