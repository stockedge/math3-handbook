---
title: Lean 4 の小さな図書館
---

本書の一部をご自身で確認することができます。このセクションには、ポーズセット、有限関数、Δシステム、名前に関するLean 4 の 4 つの短い部分があります。ソリューションのリストと合わせて 1 つのファイルを形成します。 Mathlib バージョン 4.36.0 を使用した Lean 4 はこれを受け入れ、`#print axioms` はその定理として Lean の通常の 3 つの公理のみを指定しました。各作品の後に質問があり、@chk:fpax-library は 4 つの質問をまとめています。

Leanなしでも作品を読むことができます。まずステートメントを見てください。 `by` の後の行はプログラムのコマンドです。

## ポーズセットと汎用フィルター

```lean
import Mathlib.Order.Ideal
import Mathlib.Order.Zorn
import Mathlib.Data.Set.Countable
import Mathlib.Data.Set.Pairwise.Lattice
import Mathlib.SetTheory.ZFC.Basic

namespace Forcing

section Posets

open Order OrderDual

variable {P : Type*} [Preorder P]

/-- Smaller conditions know more. -/
def IsDense (D : Set P) : Prop := ∀ p, ∃ d ∈ D, d ≤ p

structure IsFilter (G : Set P) : Prop where
  nonempty : G.Nonempty
  up : ∀ q ∈ G, ∀ r, q ≤ r → r ∈ G
  common : ∀ q ∈ G, ∀ r ∈ G, ∃ s ∈ G, s ≤ q ∧ s ≤ r

theorem exists_generic {ι : Type*} [Countable ι] (p : P) (D : ι → Set P)
    (hD : ∀ i, IsDense (D i)) :
    ∃ G : Set P, IsFilter G ∧ p ∈ G ∧ ∀ i, ∃ d ∈ D i, d ∈ G := by
  have := Encodable.ofCountable ι
  let C (i : ι) : Cofinal Pᵒᵈ := ⟨ofDual ⁻¹' D i, fun q => hD i (ofDual q)⟩
  let I := idealOfCofinals (toDual p) C
  have hp : toDual p ∈ I := mem_idealOfCofinals _ C
  refine ⟨toDual ⁻¹' I, ⟨⟨p, hp⟩, ?_, ?_⟩, hp, ?_⟩
  · exact fun q hq r hqr => I.lower (toDual_le_toDual.2 hqr) hq
  · exact fun q hq r hr => I.directed (toDual q) hq (toDual r) hr
  · exact fun i => cofinal_meets_idealOfCofinals _ C i

end Posets
```

@lem:fpos-rasiowa-sikorskiです。密集合のファミリーには可算インデックス タイプ `ι` があり、`p` がフィルター内にあります。 Mathlib にはイデアルの言語で補題があり、大きな要素ほど多くのことを知っているため、証明では `toDual` で順序が逆転します。

*あなたの番です。* 2 つの密なセットが出会う必要はありません。 `D` と `E` が密で、`D` が開いている、つまりより強い条件下で閉じている場合、`D ∩ E` が密であることをLeanで証明します。

## 有限部分関数

条件は、関数であるペアの有限セットです。 Mathlib の `Finset` は、「有限」を型の一部にします。

```lean
structure Fn (I J : Type*) where
  graph : Finset (I × J)
  func : ∀ i j k, (i, j) ∈ graph → (i, k) ∈ graph → j = k

namespace Fn

variable {I J : Type*}

instance : Preorder (Fn I J) where
  le q p := p.graph ⊆ q.graph
  le_refl _ := Finset.Subset.refl _
  le_trans _ _ _ h₁ h₂ := Finset.Subset.trans h₂ h₁

open Classical in
/-- The condition `p` with one more pair `(i, j)`, for a new `i`. -/
noncomputable def add (p : Fn I J) (i : I) (j : J) (h : ∀ k, (i, k) ∉ p.graph) : Fn I J where
  graph := insert (i, j) p.graph
  func a b c hb hc := by
    simp only [Finset.mem_insert, Prod.mk.injEq] at hb hc
    rcases hb with ⟨rfl, rfl⟩ | hb <;> rcases hc with ⟨h', rfl⟩ | hc
    · rfl
    · exact absurd hc (h c)
    · exact absurd (h' ▸ hb) (h b)
    · exact p.func a b c hb hc

theorem mem_add (p : Fn I J) (i : I) (j : J) (h) : (i, j) ∈ (p.add i j h).graph := by
  simp [add]

open Classical in
theorem add_le (p : Fn I J) (i : I) (j : J) (h) : p.add i j h ≤ p :=
  Finset.subset_insert _ _

theorem dense_dom [Nonempty J] (i : I) :
    IsDense {p : Fn I J | ∃ j, (i, j) ∈ p.graph} := by
  intro p
  by_cases h : ∃ j, (i, j) ∈ p.graph
  · exact ⟨p, h, le_refl p⟩
  · obtain ⟨j⟩ := ‹Nonempty J›
    exact ⟨p.add i j (not_exists.1 h), ⟨j, mem_add ..⟩, add_le ..⟩

end Fn
```

定義 `add` には証明が含まれています。これは、もう 1 つのペアがあっても条件が関数である必要があるためです。点の付いた 4 本の線が 4 つのケースです。紙の上では、これは「$i \notin \operatorname{dom}(p)$以来」という半分の文です。最後の定理は @prop:fpos-generic-function の密度です。 $I$ が可算である場合、`exists_generic` はこれらすべてのセットを満たすフィルターを与えるため、その和集合は $I$ から $J$ までのすべての関数になります。

*あなたの番です。* $I$ を無限とし、$J$ に 2 つの要素を持たせ、$g: I \to J$ を関数とします。どこか$g$とは異なる条件が密であることを証明します。

## Δシステム

ステートメント `delta_system` は @ex:fpax-three-languages を表します。 Lean の証明には約 60 行があり、それらはソリューションの中にあります。この手順は紙での証明の手順です。一部の $n$ は数え切れないほど多くのメンバーのサイズであるため、すべてのメンバーが $n$ 要素を持っていると仮定できます。次に、$n$ で誘導を使用します。

1. ある時点で $x$ は数え切れないほど多くのメンバーに含まれています。これらのメンバーを取り出し、それぞれから $x$ を削除します。 $n - 1$ の仮説により、ルート $R$ を持つ Δ システムが得られます。 $x$を元に戻します。新しいルートは $R \cup \{x\}$ です。
2. 各ポイントは、数え切れないほど多くのメンバー内にのみ存在します。 Zorn の補題により、ペアごとに素なメンバーの最大族 $D$ が存在します。 $D$ が可算であれば、可算数のメンバーのみが $D$ のメンバーに遭遇します。したがって、一部のメンバーはそれらすべてから切り離され、$D$ は最大にはなりません。したがって、$D$ はルート $\emptyset$ で数えられません。

ここからLeanのケース 2 が始まります。仮説 `h` は、各点が可算多くのメンバーに含まれることを示しています。

```lean
      obtain ⟨D, hD⟩ := zorn_subset {D | D ⊆ F ∧ D.PairwiseDisjoint id} fun c hc hch =>
        ⟨⋃₀ c, ⟨Set.sUnion_subset fun s hs => (hc hs).1,
          (Set.pairwiseDisjoint_sUnion hch.directedOn).2 fun s hs => (hc hs).2⟩,
          fun s => Set.subset_sUnion_of_mem⟩
```

紙には「ゾーンの補題による」と書きます。ここで、チェーンの結合が、ペアごとに素なメンバーを持つ `F` のサブファミリーであることを示さなければなりません。

*あなたの番です。* `delta_system` を使用して、有限集合の不可算族に 3 つの異なるメンバー $A, B, C$ と $A \cap B = A \cap C$ があることを示します。

## 名前とその値

ここで名前には有限の多くのエントリがあり、`G` はフィルタにどの条件が含まれるかを示します。

```lean
/-- A name with finitely many entries `(name i, cond i)`. -/
inductive Name (P : Type) : Type
  | mk (n : ℕ) (name : Fin n → Name P) (cond : Fin n → P)

namespace Name

variable {P : Type}

noncomputable def value (G : P → Bool) : Name P → ZFSet.{0}
  | mk _ s p => ZFSet.range fun i : {i // G (p i)} => (s i.1).value G

def same (G : P → Bool) : Name P → Name P → Bool
  | mk _ s p, mk _ t q =>
    decide ((∀ i, G (p i) → ∃ j, G (q j) ∧ (s i).same G (t j)) ∧
      ∀ j, G (q j) → ∃ i, G (p i) ∧ (s i).same G (t j))

end Name
```

`value` の定義は @def:fnam-value の定義であり、その結果はセクション 12.2 のセットになります。このようなセットは印刷できません。関数 `same` は `true` または `false` を与え、この定理はその答えが正しいことを示しています。両方の名前の帰納法による証明は、解決策にあります。

```lean
theorem Name.same_iff {P : Type} (G : P → Bool) :
    ∀ σ τ : Name P, σ.same G τ ↔ σ.value G = τ.value G
```

したがって、集合間の方程式を計算によって証明できます。

```lean
inductive Cond
  | one | a | b

def Ga : Cond → Bool
  | .b => false
  | _ => true

def zero : Name Cond := ⟨0, Fin.elim0, Fin.elim0⟩

def ofConds {n : ℕ} (p : Fin n → Cond) : Name Cond := ⟨n, fun _ => zero, p⟩

example : (ofConds ![.a, .b]).value Ga = (ofConds ![.one]).value Ga :=
  (Name.same_iff _ _ _).1 (by decide)
```

ポセットはセクション 5.1 のもので、フィルターには条件 $\mathbb{1}$ および $a$ が含まれており、名前は $\{(\emptyset, a), (\emptyset, b)\}$ および $\{(\emptyset, \mathbb{1})\}$ です。

*あなたの番です。* $\sigma \in \tau$ に対する関数 `isIn` を書いて、それが正しいことを証明してください。

::: check chk:fpax-library
1. `IsDense (D ∩ E)` が開いた `D` であることを証明します。まず紙の上で: $p$ から $d \in D$ に進み、その後はどこですか?
2. `g` とは異なる条件が密であることを証明します。
3. 3 つのメンバー `A`、`B`、および `C` を見つけます。
4. `isIn` と書いて、`isIn_iff` という文を証明してください。
:::
