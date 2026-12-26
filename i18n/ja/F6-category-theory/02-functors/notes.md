---
title: 注意事項
---

## 歴史

The paper of Eilenberg and Mac Lane of 1945 is called "General theory of natural equivalences" [@eilenbergmaclane1945]. Its subject is the natural transformation, and categories and functors come in as the tools needed to state it.彼らの最初の例は、@thm:fnt-double-dual と @exr:fnt-character-dual の例でした。つまり、有限次元空間とその二重双対、有限アーベル群とその文字の文字のグループです。 These are isomorphic in a way that needs no choice, while a space and its dual are isomorphic only after a choice of basis. They also had the category of functors from one category to another, with the natural transformations as morphisms.

In 1945 contravariant functors were defined separately from covariant ones.この論文ではすでに双対圏を紹介しており、@def:fnt-contravariant のように、反変関手は双対圏上の共変関手であることに注意しました。 The hom-functors and the functors of two variables of @thm:fnt-bifunctor are also in the first paper. The tensor product and the group of homomorphisms of algebraic topology were the examples that Eilenberg and Mac Lane needed. The rules for composing natural transformations with functors, and the interchange law of @thm:fnt-interchange, became standard tools in the following years. Mac Lane's book [@maclane1998] is the classical account of all of this material.

## どこへ行くのか

第 3 章では、関手が 2 つの圏を自然同型に至るまで同一にするのはいつかを尋ねます。 @prop:fnt-mat-vect の関手 $\mathrm{Mat}_K \to \mathsf{Vect}_K$ が最初の例です。これは完全に忠実であり、圏の同型ではなく、第 3 章でそれが等価であることが示されています。第 4 章では、@def:fnt-hom-functors のホム関手について研究し、ホム関手からの自然な変換を記述する米田補題を証明します。プリシーブの関手 カテゴリ $[\mathcal{C}^{\mathrm{op}}, \mathsf{Set}]$ がその章の設定です。第 5 章では、小さなカテゴリからの関手上の自然な円錐、つまり @ex:fnt-diagrams のような図として極限を定義します。第 6 章では、@sec:fnt-functors の自由関手や忘却関手などの随伴関手を定義します。第 13 章では、圏、関手、自然変換の 2 圏に戻ります。

パッケージ `functors` は、有限カテゴリ間の関手の法則をチェックし、自然な変換をカウントし、関手が完全であるか忠実であるかを判断します。後の章では、有限カテゴリの表現可能な関手、極限、および付加にこれを使用します。

Mathlib [@mathlib2026] では、関手は `CategoryTheory.Functor` で、`C ⥤ D` と書かれ、`F.obj` と `F.map` および法則 `Functor.map_id` と `Functor.map_comp` を持ちます。 A natural transformation is `CategoryTheory.NatTrans`, a morphism `F ⟶ G` of the functor category `CategoryTheory.Functor.category`, with the law `NatTrans.naturality`. A natural isomorphism is an isomorphism `F ≅ G` of the functor category, and `NatIso.ofComponents` builds it from components as in @thm:fnt-componentwise-iso. The horizontal composite is `NatTrans.hcomp`, and the interchange law is `NatTrans.exchange`. Faithful and full functors are the classes `Functor.Faithful` and `Functor.Full`, and `Functor.FullyFaithful` is the structure that gives the inverse maps on hom-sets.具体的な圏は`CategoryTheory.ConcreteCategory`、忘却関手は`CategoryTheory.forget`、@ex:fnt-hom-bifunctorのホム双関手は`Functor.hom`、小圏の圏は`CategoryTheory.Cat`です。 The category $\mathsf{B}M$ of a monoid is `CategoryTheory.SingleObj`, the category of actions of a group is `Action`.二重双対への空間の自然写像は `Module.Dual.eval` であり、有限次元では同型写像 `Module.evalEquiv` です。

## その他の書籍

[@maclane1998, Chapters I and II] は関手と自然変換、圏の圏と関手圏を定義しており、代数とトポロジーからの多くの例が含まれています。 [@riehl2016, Chapter 1] has the same material with more examples, and it presents the double dual and other examples of naturality in detail. [@leinster2014, Chapter 1] is the gentlest of the three, with many short exercises on functors and naturality.
