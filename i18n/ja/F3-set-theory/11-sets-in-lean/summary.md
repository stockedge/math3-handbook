---
title: 概要
---

- Leanはセットではなく型に基づいて構築されます。タイプはオブジェクトの一種であり、`Set α` は `α` の述語のタイプです。セットに対する操作はステートメントに対する操作です。
- 各タイプは、ユニバース `Type u` および `Type u : Type (u + 1)` (@def:stl-universe-level) に存在します。ユニバースは、ZFC の適切なクラスの役割を果たします。
- `Cardinal.{u}` は等価性による `Type u` の商 (@prop:stl-cardinal-quotient)、`Ordinal.{u}` は同型による整数の商 (@prop:stl-ordinal-quotient) です。二人とも`Type (u + 1)`に住んでいます。
- Burali-Forti のパラドックスは `not_small_ordinal` になります。`Ordinal.{u}` は `Type u` (@prop:stl-not-small) のタイプと同等ではありません。
- 選択はLeanの公理です。 `propext` および `Quot.sound` とともに、これは `#print axioms` が Mathlib のほとんどに対して示す 3 つの公理の 1 つであり、排中を与えます。
- プリセットは、子がタイプ (@def:stl-pre-set) によってインデックス付けされるツリーです。その外延等価による商 `ZFSet` は ZFC のモデルであり、Mathlib は各公理 (@thm:stl-zfset-axioms) を証明します。
- Mathlib は、ケーニッヒの定理 $\kappa \cdot \kappa = \kappa$ と $2^{\aleph_0} \ne \aleph_\omega$ (@thm:stl-milestone) を証明します。最後の証明には 4 行かかります。
