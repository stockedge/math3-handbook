---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:fpax-opening
1. いいえ、ファイルは正しいです。これは、CH が公理なしでは導出できないため、CH が純粋な論理の真理ではないことを証明します。これは真実であり、ZFC については何も述べていません。 `ZFC` の定義を読む必要があります。
2. 分離と置換の公理は無限にあります。ファイルは、数式を取得して公理を与えるルールによって公理のセットを定義する必要があります。
3. いいえ。定理によれば、ZFC が一貫している場合、ZFC はそれを証明しません。 Lean の型理論は ZFC よりも強力です。
:::

::: answer chk:fpax-sets
1. 2 つのブランチのそれぞれが 2 つのツリーの 1 つであるため、$2 \cdot 2 = 4$ ツリーがあります。 $\{0\}$、$\{\{0\}\}$、そして $\{0, \{0\}\}$ の 3 つのセットが与えられます。
2. いいえ。空の枝が 2 つあるツリーと空の枝が 1 つあるツリーは同じセット $\{0\}$ であり、枝の数が異なります。
3. $(x_i)_{i : \alpha}$ のべき集合のツリーは、インデックス タイプ `Set α` を持ちます。 $\mathcal{U}$ 上のツリーの定義には、$\mathcal{U}$ のインデックス タイプが必要です。
:::

::: answer chk:fpax-syntax
1. 外側から: $\exists\, \forall\, \neg\, 1 \in 0$。内側から: $\exists\, \forall\, \neg\, 0 \in 1$。
2. ZFC の公式は有限テキストです。無限リストの場合、1 つの式が「ZFC のすべての公理」と言えるため、数え切れないほど多くの式が存在することになります。コンパクト性定理は成り立ちません。
3. $\{x \in x\}$ から $\forall x\, x \in x$ を導出できます。仮説は 1 つの要素について語り、それらすべてについての結論を述べます。ある要素がそれ自体に存在し、別の要素が存在しないという構造は、これが間違っていることを示しています。
4. `ax` と $\Gamma = \{\varphi\}$ の行。こちらが全文です。また、各構造 `BModel` に対するセクション 12.5 の健全性定理もあり、その等価性とメンバーシップは完全なブール代数の値を持ちます。 The last theorem says: if all of $T$ has the value $1$ and $\varphi$ has not, then $\varphi$ cannot be derived from $T$.

```lean
import Mathlib.Data.Fin.VecNotation
import Mathlib.Order.CompleteBooleanAlgebra

inductive Fml : ℕ → Type
  | fls {n} : Fml n
  | mem {n} (i j : Fin n) : Fml n
  | eq {n} (i j : Fin n) : Fml n
  | imp {n} (φ ψ : Fml n) : Fml n
  | all {n} (φ : Fml (n + 1)) : Fml n

namespace Fml

def neg {n} (φ : Fml n) : Fml n := imp φ fls

def map : {n m : ℕ} → (Fin n → Fin m) → Fml n → Fml m
  | _, _, _, fls => fls
  | _, _, f, mem i j => mem (f i) (f j)
  | _, _, f, eq i j => eq (f i) (f j)
  | _, _, f, imp φ ψ => imp (φ.map f) (ψ.map f)
  | _, _, f, all φ => all (φ.map (Fin.cons 0 fun i => (f i).succ))

/-- The variable 0 becomes `i`, and each variable `k + 1` becomes `k`. -/
def inst {n} (φ : Fml (n + 1)) (i : Fin n) : Fml n := φ.map (Fin.cons i id)

end Fml

open Fml

inductive Prf : {n : ℕ} → Set (Fml n) → Fml n → Prop
  | ax {n} {Γ : Set (Fml n)} {φ} : φ ∈ Γ → Prf Γ φ
  | impI {n} {Γ : Set (Fml n)} {φ ψ} : Prf (insert φ Γ) ψ → Prf Γ (imp φ ψ)
  | impE {n} {Γ : Set (Fml n)} {φ ψ} : Prf Γ (imp φ ψ) → Prf Γ φ → Prf Γ ψ
  | raa {n} {Γ : Set (Fml n)} {φ} : Prf (insert (neg φ) Γ) fls → Prf Γ φ
  | allI {n} {Γ : Set (Fml n)} {φ} : Prf (map Fin.succ '' Γ) φ → Prf Γ (all φ)
  | allE {n} {Γ : Set (Fml n)} {φ} (i) : Prf Γ (all φ) → Prf Γ (inst φ i)
  | eqI {n} {Γ : Set (Fml n)} (i) : Prf Γ (eq i i)
  | eqE {n} {Γ : Set (Fml n)} {i j} (φ) :
      Prf Γ (eq i j) → Prf Γ (inst φ i) → Prf Γ (inst φ j)

def Independent (T : Set (Fml 0)) (φ : Fml 0) : Prop :=
  ¬ Prf T φ ∧ ¬ Prf T (neg φ)

/-- If no set is a member of itself, then no set contains all sets. -/
theorem no_universal_set :
    Prf (n := 0) {all (neg (mem 0 0))} (all (neg (all (mem 0 1)))) :=
  .allI (.impI (.impE
    (.allE (φ := neg (mem 0 0)) 0 (.ax (.inr ⟨_, rfl, rfl⟩)))
    (.allE (φ := mem 0 1) 0 (.ax (.inl rfl)))))

/-- A structure whose equality and membership have values in `B`. -/
structure BModel (B : Type*) [CompleteBooleanAlgebra B] where
  M : Type*
  E : M → M → B
  R : M → M → B
  refl : ∀ x, E x x = ⊤
  symm : ∀ x y, E x y ≤ E y x
  trans : ∀ x y z, E x y ⊓ E y z ≤ E x z
  left : ∀ x y z, E x y ⊓ R x z ≤ R y z
  right : ∀ x y z, E x y ⊓ R z x ≤ R z y

namespace BModel

variable {B : Type*} [CompleteBooleanAlgebra B] (V : BModel B)

def val : {n : ℕ} → Fml n → (Fin n → V.M) → B
  | _, fls, _ => ⊥
  | _, mem i j, v => V.R (v i) (v j)
  | _, eq i j, v => V.E (v i) (v j)
  | _, imp φ ψ, v => val φ v ⇨ val ψ v
  | _, all φ, v => ⨅ x, val φ (Fin.cons x v)

theorem val_map {n} (φ : Fml n) : ∀ {m} (f : Fin n → Fin m) (v : Fin m → V.M),
    V.val (φ.map f) v = V.val φ (v ∘ f) := by
  induction φ with
  | fls | mem | eq => intros; rfl
  | imp φ ψ h₁ h₂ => intro m f v; simp only [Fml.map, val, h₁, h₂]
  | all φ h =>
    intro m f v
    simp only [Fml.map, val, h]
    refine iInf_congr fun x => congrArg _ (funext fun i => ?_)
    refine Fin.cases rfl (fun i => rfl) i

theorem val_inst {n} (φ : Fml (n + 1)) (i : Fin n) (v : Fin n → V.M) :
    V.val (inst φ i) v = V.val φ (Fin.cons (v i) v) := by
  rw [inst, val_map]
  exact congrArg _ (funext fun k => Fin.cases rfl (fun _ => rfl) k)

theorem val_congr {n} (φ : Fml n) : ∀ (b : B) (v w : Fin n → V.M),
    (∀ i, b ≤ V.E (v i) (w i)) → b ≤ V.val φ v → b ≤ V.val φ w := by
  induction φ with
  | fls => exact fun _ _ _ _ h => h
  | mem i j =>
    intro b v w h hv
    exact (le_inf (h j) ((le_inf (h i) hv).trans (V.left _ _ _))).trans (V.right _ _ _)
  | eq i j =>
    intro b v w h hv
    exact (le_inf ((le_inf ((h i).trans (V.symm _ _)) hv).trans (V.trans _ _ _)) (h j)).trans
      (V.trans _ _ _)
  | imp φ ψ h₁ h₂ =>
    intro b v w h hv
    refine le_himp_iff.2 (h₂ _ v w (fun i => inf_le_left.trans (h i)) ?_)
    have := h₁ (b ⊓ V.val φ w) w v
      (fun i => inf_le_left.trans ((h i).trans (V.symm _ _))) inf_le_right
    exact (le_inf (inf_le_left.trans hv) this).trans himp_inf_le
  | all φ ih =>
    intro b v w h hv
    refine le_iInf fun x => ih b (Fin.cons x v) (Fin.cons x w) (fun i => ?_)
      (hv.trans (iInf_le _ x))
    exact Fin.cases (le_top.trans (V.refl x).ge) h i

theorem soundness {n} {Γ : Set (Fml n)} {φ} (h : Prf Γ φ) : ∀ (b : B) (v : Fin n → V.M),
    (∀ ψ ∈ Γ, b ≤ V.val ψ v) → b ≤ V.val φ v := by
  induction h with
  | ax h => exact fun b v H => H _ h
  | impI _ ih =>
    intro b v H
    refine le_himp_iff.2 (ih _ v fun ψ hψ => ?_)
    rcases hψ with rfl | hψ
    · exact inf_le_right
    · exact inf_le_left.trans (H ψ hψ)
  | impE _ _ h₁ h₂ =>
    exact fun b v H => (le_inf (h₁ b v H) (h₂ b v H)).trans himp_inf_le
  | @raa n Γ φ _ ih =>
    intro b v H
    have := ih (b ⊓ (V.val φ v)ᶜ) v fun ψ hψ => ?_
    · exact (disjoint_compl_right_iff.1 (disjoint_iff_inf_le.2 this))
    · rcases hψ with rfl | hψ
      · exact inf_le_right.trans (himp_bot _).ge
      · exact inf_le_left.trans (H ψ hψ)
  | allI _ ih =>
    intro b v H
    refine le_iInf fun x => ih b (Fin.cons x v) ?_
    rintro _ ⟨ψ, hψ, rfl⟩
    rw [val_map]
    exact H ψ hψ
  | allE i _ ih =>
    intro b v H
    rw [val_inst]
    exact (ih b v H).trans (iInf_le _ (v i))
  | eqI i => exact fun b v _ => le_top.trans (V.refl _).ge
  | @eqE n Γ i j φ _ _ h₁ h₂ =>
    intro b v H
    have := h₂ b v H
    rw [val_inst] at this ⊢
    refine V.val_congr φ b _ _ (fun k => ?_) this
    exact Fin.cases (h₁ b v H) (fun k => le_top.trans (V.refl _).ge) k

theorem independent {T : Set (Fml 0)} {φ : Fml 0} (hT : ∀ ψ ∈ T, V.val ψ ![] = ⊤)
    (h : V.val φ ![] ≠ ⊤) : ¬ Prf T φ := fun p =>
  h (top_le_iff.1 (V.soundness p ⊤ _ fun ψ hψ => (hT ψ hψ).ge))

end BModel
```
:::

::: answer chk:fpax-boolean
1. $\lVert \emptyset \in \sigma \rVert = a \wedge \lVert \emptyset = \emptyset \rVert = a$。 2 番目の値は、$\lVert \check{1} \subseteq \tau \rVert = \lVert \emptyset \in \tau \rVert = 1$ です。さらに、$\lVert \tau \subseteq \check{1} \rVert = (1 \Rightarrow 1) \wedge (b \Rightarrow \lVert \check{1} \in \check{1} \rVert) = (b \Rightarrow 0) = a$。つまり$\lVert \tau = \check{1} \rVert = a$。
2. $\rho = \{(\emptyset, 0)\}$。 The entry has the value $0$, so it says nothing.
3. 値 $0$ のエントリはカウントされません。 So a name stands for the set of all sets of its entries with the value $1$, by recursion. The names are the trees of Section 12.2 with some useless branches.
4. In the second half we exchange $\sigma$ and $\rho$. Then the first name of the smaller triple comes from $\rho$, and its level need not be smaller than the level of $\sigma$. The largest of the three levels becomes smaller in both halves.
:::

::: answer chk:fpax-bvm-zfc
1. The rule raa: from $z \wedge \neg v = 0$ we concluded $z \le v$, and this needs $\neg \neg v = v$. For an algebra without this law, for example the open sets of a space, the other rules stay sound. We lose the proofs by contradiction, and get a model of intuitionistic logic.
2. $v = 0, a, b, 1$ の場合は $\{(\emptyset, v)\}$ です。 $\chi \subseteq \sigma$ の値は $v \Rightarrow a$ です。 $v = 0$、$v = a$の場合は$1$です。
3. 明確な最小順序数は存在しますが、値 $v$ を持つこのレベルの名前は多数存在する可能性があり、場合によっては無限に存在する場合もあります。すべての名前をレベルまで引き上げるので、どちらかを選択する必要はありません。
4. この結果は、「ZFC に一貫性がある場合」から始まります。 ZFC が矛盾している場合でも、ZFC は $\lVert \bot \rVert = 0 \ne 1$ を証明します。その場合、ZFC はすべてを証明します。 $\varphi = \bot$ の場合、結果として言えることは、ZFC が一貫している場合、ZFC は $\bot$ を証明しないということだけです。
:::

::: answer chk:fpax-cohen
1. 「$(\alpha, n)$ と $(\beta, n)$ が $\operatorname{dom}(p)$ にないような $n$ が存在する」というステップは失敗します。行 $\alpha$ と $\beta$ が一致するテーブルのセットは開いていて、閉じていて空ではないため、$\lVert c_\alpha = c_\beta \rVert \ne 0$ になります。セット $5$ には $32$ サブセットしかないので、これは当然のことです。
2. 値は$U_{\alpha, 0} \cup U_{\beta, 0}$です。このセットは開いていて閉じているので、結合です。 $x(\alpha, 0) = 0$ と $x(\beta, 0) = 1$ を含むテーブルがその中にあります。
3. $2^{\aleph_0} \ge \aleph_5$ の値は $1$ です。 $\mathbf{V}$ の 1 対 1 関数 $h: \omega_5 \to \mathcal{P}(\omega)$ を考えます。 @lem:fpax-check により、$\check{h}$ は値 $1$ と 1 対 1 になり、その値は $\check{\omega}$ のサブセットになります。 $\mathbf{V}$ のすべての基数は、値 $1$ を保持します。
4. @lem:fpax-ccc は失敗します。$\omega_1$ 条件 $\{(0, \alpha)\}$ はペアごとに互換性がありません。汎用関数は、$\omega$ を $\omega_1$ にマップします。これは、各 $\alpha < \omega_1$ について、範囲内に $\alpha$ を含む条件が密であるためです。したがって、「$\check{\omega}_1$ は数えられる」の値は $1$ になります。
:::

::: answer chk:fpax-ctm
1. $\neg$CH は $\omega_2$ について話します。証明には、$\aleph_1$ と $\aleph_2$ が $M$ と $M[G]$ に存在し、$M$ が可算集合の和集合を数えられることが必要です。これらはすべて注文タイプを使用します。
2. ブール値は、セットの完全なタイプに対して計算されます。これはすべての関数の置換を満たしているため、プログラムは単一のインスタンスを要求することはありません。
3. In the lower road.上の道路には$\mathbf{V}$の$\omega_2$があり、その名前は$\check{\omega}_2$です。 「$\check{\omega}_2$ は 2 番目の数えられない枢機卿です」という文の値は $1$ です。
:::

::: answer chk:fpax-library
1. $p$ から $d \le p$ で $d \in D$ に移動し、次に $e \le d$ で $d$ から $e \in E$ に移動します。 $D$が開いているので、$e \in D$。

```lean
theorem IsDense.inter {P : Type*} [Preorder P] {D E : Set P} (hD : IsDense D) (hE : IsDense E)
    (open' : ∀ p ∈ D, ∀ q ≤ p, q ∈ D) : IsDense (D ∩ E) := fun p =>
  let ⟨d, hd, hdp⟩ := hD p
  let ⟨e, he, hed⟩ := hE d
  ⟨e, ⟨open' d hd e hed, he⟩, hed.trans hdp⟩
```

2. $p$ の領域は有限で、$I$ は無限です。したがって、ドメインの外に $i$ があります。 $(i, j)$ と $j \ne g(i)$ のペアを追加します。以下の 2 番目の定理は、これを `exists_generic` と組み合わせます。可算 $I$ に対して、$I$ から $J$ までの関数 $g$ があり、その有限部分がフィルターの条件となります。

```lean
namespace Fn

variable {I J : Type*}

open Classical in
theorem dense_differs [Infinite I] [Nontrivial J] (g : I → J) :
    IsDense {p : Fn I J | ∃ i j, (i, j) ∈ p.graph ∧ j ≠ g i} := by
  intro p
  obtain ⟨i, hi⟩ := Infinite.exists_notMem_finset (p.graph.image Prod.fst)
  obtain ⟨j, hj⟩ := exists_ne (g i)
  exact ⟨p.add i j fun k hk => hi (Finset.mem_image_of_mem Prod.fst hk),
    ⟨i, j, mem_add .., hj⟩, add_le ..⟩

theorem exists_generic_function [Countable I] [Nonempty J] (p : Fn I J) :
    ∃ g : I → J, ∃ G : Set (Fn I J), IsFilter G ∧ p ∈ G ∧
      ∀ i j, g i = j ↔ ∃ q ∈ G, (i, j) ∈ q.graph := by
  obtain ⟨G, hG, hp, h⟩ := exists_generic p _ (dense_dom (J := J))
  choose d hd hdG using h
  choose g hg using hd
  refine ⟨g, G, hG, hp, fun i j => ⟨?_, ?_⟩⟩
  · rintro rfl
    exact ⟨d i, hdG i, hg i⟩
  · rintro ⟨q, hq, hj⟩
    obtain ⟨s, -, hs, hs'⟩ := hG.common _ (hdG i) q hq
    exact s.func i _ _ (hs (hg i)) (hs' hj)

end Fn
```

3. まずはΔ系補題の証明。

```lean
theorem delta_system_card {α : Type*} [DecidableEq α] (n : ℕ) :
    ∀ F : Set (Finset α), ¬ F.Countable → (∀ A ∈ F, A.card = n) →
      ∃ R, ∃ D ⊆ F, ¬ D.Countable ∧ ∀ A ∈ D, ∀ B ∈ D, A ≠ B → A ∩ B = R := by
  induction n with
  | zero =>
    intro F hF hn
    exact absurd ((Set.countable_singleton ∅).mono fun A hA =>
      Finset.card_eq_zero.1 (hn A hA)) hF
  | succ n ih =>
    intro F hF hn
    by_cases h : ∃ x, ¬ {A ∈ F | x ∈ A}.Countable
    · -- Case 1: one point `x` is in uncountably many members.
      obtain ⟨x, hx⟩ := h
      have inj : Set.InjOn (fun A => A.erase x) {A ∈ F | x ∈ A} := fun A hA B hB e => by
        rw [← Finset.insert_erase hA.2, ← Finset.insert_erase hB.2]
        exact congrArg (insert x) e
      obtain ⟨R, D, hD, hDu, hR⟩ := ih ((fun A => A.erase x) '' {A ∈ F | x ∈ A})
        (fun hc => hx (Set.countable_of_injective_of_countable_image inj hc))
        (by rintro _ ⟨A, hA, rfl⟩; simp [Finset.card_erase_of_mem hA.2, hn A hA.1])
      have back : ∀ B ∈ D, x ∉ B ∧ insert x B ∈ F := fun B hB => by
        obtain ⟨A, hA, rfl⟩ := hD hB
        exact ⟨Finset.notMem_erase x A, by simpa [Finset.insert_erase hA.2] using hA.1⟩
      refine ⟨insert x R, insert x '' D, ?_, fun hc => hDu ?_, ?_⟩
      · rintro _ ⟨B, hB, rfl⟩
        exact (back B hB).2
      · refine Set.countable_of_injective_of_countable_image (fun A hA B hB e => ?_) hc
        rw [← Finset.erase_insert (back A hA).1, ← Finset.erase_insert (back B hB).1]
        exact congrArg (fun C => C.erase x) e
      · rintro _ ⟨A, hA, rfl⟩ _ ⟨B, hB, rfl⟩ hAB
        rw [← Finset.insert_inter_distrib, hR A hA B hB fun e => hAB (e ▸ rfl)]
    · -- Case 2: each point is in countably many members. Take a maximal disjoint family.
      have h : ∀ x, {A ∈ F | x ∈ A}.Countable := fun x => not_not.1 fun hx => h ⟨x, hx⟩
      obtain ⟨D, hD⟩ := zorn_subset {D | D ⊆ F ∧ D.PairwiseDisjoint id} fun c hc hch =>
        ⟨⋃₀ c, ⟨Set.sUnion_subset fun s hs => (hc hs).1,
          (Set.pairwiseDisjoint_sUnion hch.directedOn).2 fun s hs => (hc hs).2⟩,
          fun s => Set.subset_sUnion_of_mem⟩
      refine ⟨∅, D, hD.prop.1, fun hDc => ?_, fun A hA B hB hAB =>
        Finset.disjoint_iff_inter_eq_empty.1 (hD.prop.2 hA hB hAB)⟩
      have hU : (⋃ A ∈ D, ⋃ x ∈ A, {B ∈ F | x ∈ B}).Countable :=
        hDc.biUnion fun A _ => A.countable_toSet.biUnion fun x _ => h x
      obtain ⟨A, hA, hAU⟩ := Set.not_subset.1 fun hs => hF (hU.mono hs)
      have disj : ∀ B ∈ D, ∀ x ∈ B, x ∉ A := fun B hB x hxB hxA =>
        hAU (Set.mem_biUnion hB (Set.mem_biUnion hxB ⟨hA, hxA⟩))
      have hAD : A ∈ D := hD.le_of_ge ⟨Set.insert_subset hA hD.prop.1,
        hD.prop.2.insert fun B hB _ => Finset.disjoint_right.2 (disj B hB)⟩
        (Set.subset_insert A D) (Set.mem_insert A D)
      obtain ⟨x, hx⟩ := Finset.card_pos.1 (by rw [hn A hA]; exact n.succ_pos)
      exact disj A hAD x hx hx

theorem delta_system {α : Type*} [DecidableEq α] (F : Set (Finset α)) (hF : ¬ F.Countable) :
    ∃ R, ∃ D ⊆ F, ¬ D.Countable ∧ ∀ A ∈ D, ∀ B ∈ D, A ≠ B → A ∩ B = R := by
  obtain ⟨n, hn⟩ : ∃ n : ℕ, ¬ {A ∈ F | A.card = n}.Countable := by
    by_contra! h
    exact hF ((Set.countable_iUnion h).mono fun A hA =>
      (Set.mem_iUnion (s := fun n => {A ∈ F | A.card = n})).2 ⟨A.card, hA, rfl⟩)
  obtain ⟨R, D, hD, h⟩ := delta_system_card n {A ∈ F | A.card = n} hn fun A hA => hA.2
  exact ⟨R, D, fun A hA => (hD hA).1, h⟩
```

不可算集合 $D$ は無限であるため、3 つの異なるメンバーがあります。すべての交差はルートです。

```lean
example {α : Type*} [DecidableEq α] (F : Set (Finset α)) (hF : ¬ F.Countable) :
    ∃ A ∈ F, ∃ B ∈ F, ∃ C ∈ F, A ≠ B ∧ A ≠ C ∧ B ≠ C ∧ A ∩ B = A ∩ C := by
  obtain ⟨R, D, hD, hc, h⟩ := delta_system F hF
  have hinf : D.Infinite := fun hf => hc hf.countable
  obtain ⟨t, ht, h3⟩ := hinf.exists_subset_card_eq 3
  obtain ⟨A, B, C, hAB, hAC, hBC, rfl⟩ := Finset.card_eq_three.1 h3
  have hA := ht (show A ∈ _ by simp)
  have hB := ht (show B ∈ _ by simp)
  have hC := ht (show C ∈ _ by simp)
  exact ⟨A, hD hA, B, hD hB, C, hD hC, hAB, hAC, hBC, by rw [h A hA B hB hAB, h A hA C hC hAC]⟩
```

4. まずは`same`が正しいという証明です。一方の側でカウントされる各エントリがもう一方の側にパートナーを持つ場合、2 つの名前は同じ値になります。

```lean
theorem Name.same_iff {P : Type} (G : P → Bool) :
    ∀ σ τ : Name P, σ.same G τ ↔ σ.value G = τ.value G
  | mk _ s p, mk _ t q => by
    simp only [same, value, decide_eq_true_eq, same_iff G (s _) (t _)]
    constructor
    · rintro ⟨h₁, h₂⟩
      ext z
      simp only [ZFSet.mem_range, Subtype.exists]
      constructor
      · rintro ⟨i, hi, rfl⟩
        obtain ⟨j, hj, e⟩ := h₁ i hi
        exact ⟨j, hj, e.symm⟩
      · rintro ⟨j, hj, rfl⟩
        obtain ⟨i, hi, e⟩ := h₂ j hj
        exact ⟨i, hi, e⟩
    · intro h
      simp only [ZFSet.ext_iff, ZFSet.mem_range, Subtype.exists] at h
      refine ⟨fun i hi => ?_, fun j hj => ?_⟩
      · obtain ⟨j, hj, e⟩ := (h _).1 ⟨i, hi, fun _ => .rfl⟩
        exact ⟨j, hj, ZFSet.ext fun z => (e z).symm⟩
      · obtain ⟨i, hi, e⟩ := (h _).2 ⟨j, hj, fun _ => .rfl⟩
        exact ⟨i, hi, ZFSet.ext e⟩
```

`G` の条件を持つ $\tau$ の一部のエントリが $\sigma$ と同じ値を持つ場合、名前 $\sigma$ は $\tau$ に含まれます。

```lean
def Name.isIn {P : Type} (G : P → Bool) (σ : Name P) : Name P → Bool
  | mk _ t q => decide (∃ j, G (q j) ∧ σ.same G (t j))

theorem Name.isIn_iff {P : Type} (G : P → Bool) (σ : Name P) :
    ∀ τ : Name P, σ.isIn G τ ↔ σ.value G ∈ τ.value G
  | mk _ t q => by
    simp only [isIn, value, same_iff, decide_eq_true_eq, ZFSet.mem_range, Subtype.exists]
    exact ⟨fun ⟨j, hj, e⟩ => ⟨j, hj, e.symm⟩, fun ⟨j, hj, e⟩ => ⟨j, hj, e.symm⟩⟩

end Forcing
```
:::

::: answer chk:fpax-open
1. 何もありません。仮説 `h` が結論です。 「if A, then A」が true であるため、カーネルはそれを受け入れます。
2. これはあなたの選択次第です。 $\mathbf{L}$ の GCH の場合、凝縮補題が必要であり、その前に集合関数としてレベル $L_\alpha$ の充足関係が必要です。 Scott の定理の場合、Łoś の定理をスキーマとして使用するクラスの超能力が必要です。
:::

## 演習

::: solution exr:fpax-tree-three
$n$ のツリーの枝は $0, 1, \dots, n - 1$ のツリーです。 $n = 3$ の場合、3 つの分岐のポイント数は $1$、$2$、$4$ で、ルートを含めると $8$ になります。一般に、$2^n$ ポイントがあります。帰納法により、番号は $1 + 2^0 + 2^1 + \cdots + 2^{n-1} = 2^n$ になります。
:::

::: solution exr:fpax-tree-one
$e$ を枝のないツリーとする。 1 つの要素と分岐 $e$ を持つインデックス タイプ `Unit` と、すべての分岐 $e$ を持つインデックス タイプ $\mathbb{N}$ を考えてみましょう。最初のツリーの各ブランチは、2 番目のツリーのブランチ $0$ とセットとして等しくなります。 2 番目のツリーの各ブランチは、セットとして最初のツリーの唯一のブランチと同等です。どちらの場合も、$e$ と $e$ を比較しますが、どちらの条件も空です。
:::

::: solution exr:fpax-reflexive
$\lVert \emptyset \in \rho \rVert = (a \wedge 1) \vee (b \wedge \lVert \emptyset = \check{1} \rVert) = a \vee (b \wedge 0) = a$、および$\lVert \check{1} \in \rho \rVert = (a \wedge 0) \vee (b \wedge 1) = b$。つまり、$\lVert \rho \subseteq \rho \rVert = (a \Rightarrow a) \wedge (b \Rightarrow b) = 1$。

すべての名前について、これは @prop:fpax-bvm-equality のパート 1 です。以下はセクション 12.4 のタイプ `BSet` に対する Lean での証明です。

```lean
namespace BSet

variable {B : Type u} [CompleteBooleanAlgebra B]

theorem eq_refl : ∀ x : BSet B, x.eq x = ⊤
  | mk _ s p => by
    have h i : p i ≤ p i ⊓ (s i).eq (s i) := by rw [eq_refl (s i), inf_top_eq]
    refine top_le_iff.1 (le_inf (le_iInf fun i => ?_) (le_iInf fun i => ?_)) <;>
      exact le_himp_iff.2 (inf_le_right.trans ((h i).trans (le_iSup_of_le i le_rfl)))

end BSet
```
:::

::: solution exr:fpax-pairing-data
From the inside the variables $w, z, y, x$ are $0, 1, 2, 3$.したがって、公理は $\forall\, \forall\, \exists\, \forall\, (0 \in 1 \leftrightarrow 0 = 3 \vee 0 = 2)$ です。 $\exists$ がない場合は、$\forall\, \forall\, \neg \forall\, \neg \forall\, (0 \in 1 \leftrightarrow 0 = 3 \vee 0 = 2)$ です。量化子は 4 つあります。 The sign $\neg$ binds no variable, so the numbers stay the same.
:::

::: solution exr:fpax-tree-ext
First, each tree is equal to itself as a set, by induction on the tree: for the branch $x_i$ choose the branch $x_i$.したがって、各ブランチ $x_i$ は $x$ の要素です。

$x = (x_i)_{i : \alpha}$ と $y = (y_j)_{j : \beta}$ は同じ要素を持つものとします。 For $i : \alpha$ the tree $x_i$ is an element of $x$, so it is an element of $y$. This says that there is a $j$ such that $x_i$ and $y_j$ are equal as sets. In the same way we find an $i$ for each $j$. @def:fpax-psetの条件はこの2つです。
:::

::: solution exr:fpax-three-atoms
$\lVert \sigma = \emptyset \rVert = (\{1\} \Rightarrow 0) = \{2, 3\}$と$\lVert \sigma = \sigma \rVert = \{1, 2, 3\}$があります。それで
$$ \lVert \sigma \in \tau \rVert = (\{1, 2\} \cap \{2, 3\}) \cup \{2, 3\} = \{2, 3\}, \qquad \lVert \emptyset \in \tau \rVert = \{1, 2\} \cup (\{2, 3\} \cap \{2, 3\}) = \{1, 2, 3\} . $$
In the world $1$ we have $\sigma = \{\emptyset\}$ and $\tau = \{\emptyset\}$, so $\sigma \notin \tau$. In the world $2$ we have $\sigma = \emptyset$, and $\emptyset$ is in $\tau$ by both entries. In the world $3$ we have $\sigma = \emptyset$ and $\tau = \{\sigma\} = \{\emptyset\}$. So $\emptyset \in \tau$ in all worlds, and $\sigma \in \tau$ in the worlds $2$ and $3$.
:::

::: solution exr:fpax-eight-names
結合の法則により、$\lVert \emptyset \in \sigma_T \rVert = \bar{T}$ が得られます。したがって、$\lVert \sigma_S \subseteq \sigma_T \rVert = \bigwedge_{s \in S} (s \Rightarrow \bar{T}) = (\bar{S} \Rightarrow \bar{T})$ となり、式は次のようになります。

パート 1: $x \Rightarrow x$ は $1$ です。パート 2: 式は対称です。 Part 3: let $z$ be the meet of the values for $S, T$ and for $T, R$. @eq:fpax-implies、$z \wedge \bar{S} \le \bar{T}$、$z \wedge \bar{T} \le \bar{R}$ による。つまり$z \wedge \bar{S} \le \bar{R}$、同様に$z \wedge \bar{R} \le \bar{S}$です。

値は $\bar{S} = \bar{T}$ の場合、正確には $1$ です。結合は、$\emptyset$ の場合は $0$、$\{a\}$ の場合は $a$、$\{b\}$ の場合は $b$、他の 5 つのセットの場合は $1$ です。したがって、$1 + 1 + 1 + 25 = 28$ のペアがあります。
:::

::: solution exr:fpax-bounded
式 $\forall x \in \sigma\ \varphi(x)$ は $\neg \exists x \in \sigma\ \neg \varphi(x)$ です。 So its value is
$$ \neg \bigvee_{(\pi, a) \in \sigma} a \wedge \neg \lVert \varphi(\pi) \rVert = \bigwedge_{(\pi, a) \in \sigma} \neg a \vee \lVert \varphi(\pi) \rVert . $$
たとえば、$\lVert \emptyset \in \sigma \rVert = a$ と $\lVert \check{1} \in \sigma \rVert = a \wedge \lVert \check{1} = \emptyset \rVert = 0$。 So the value is $(1 \Rightarrow a) \wedge (b \Rightarrow 0) = a$. $a$ ワールドでは両方の名前が $\{\emptyset\}$ であり、$b$ ワールドではセット $\tau$ は $\sigma = \emptyset$ のサブセットではありません。
:::

::: solution exr:fpax-supremum
@thm:fpos-completion の証明から 3 つの事実がわかります。 $q \le p$の場合は$e(q) \le e(p)$。 $e(p) \wedge e(q) = 0$ の場合に限り、$p \perp q$ があります。各 $c \in \mathbb{B}$ は、すべての $e(p) \le c$ の結合です。したがって、$c \ne 0$ には、$e(p) \le c$ を備えた $p$ があります。さらに$c \le e(p')$であれば$p$、$p'$も互換性があり、$e(r) \le c$を搭載した$r \le p, p'$もございます。 We call this (∗).

*主張1.* $e(p) \le \bigvee S$と仮定し、$q \le p$とする。次に$0 \ne e(q) = \bigvee_{s \in S} e(q) \wedge s$。したがって、いくつかの $e(q) \wedge s \ne 0$、および (*) は $e(r) \le s$ を含む $r \le q$ を与えます。逆に、$p$ より下に集合が密であるとし、$c = e(p) \wedge \neg \bigvee S \ne 0$ を想定します。 (*) には、$e(r) \le c$ を備えた $r \le p$ があります。一部の$q \le r$には$e(q) \le s \le \bigvee S$が搭載されています。しかし、$e(q) \le e(r) \le \neg \bigvee S$、矛盾しています。

*請求項 2.* $e(p) \le (v \Rightarrow w)$、$q \le p$、$e(q) \le v$ の場合は、$e(q) \le e(p) \wedge v \le w$。逆に、$c = e(p) \wedge v \wedge \neg w \ne 0$ とします。 (*) には $e(q) \le c$ を備えた $q \le p$ があります。したがって、$e(q) \le v$、仮説により $e(q) \le w$ が得られます。しかし、$e(q) \le \neg w$、矛盾しています。

*$\in$ および $=$ のパート 1。* @def:fnam-star の帰納法を使用します。 $\pi^e \in \tau^e$ の値は、$e(r) \wedge \lVert \pi^e = \rho^e \rVert$ と $(\rho, r) \in \tau$ の結合です。請求項 1 と仮説によれば、$e(p)$ は、一部の $(\rho, r) \in \tau$ について、$e(q) \le e(r)$ および $q \Vdash^* \pi = \rho$ を含むすべての $q$ のセットが $p$ よりも密である場合にのみ、その下にあります。 $\Vdash^*$ の条項では、$e(q) \le e(r)$ の代わりに $q \le r$ があります。これは密度に違いはありません。$e(q) \le e(r)$ の場合、$q$ と $r$ は互換性があり、両方を下回る条件になります。

$\sigma = \tau$ については、最初に表示します
$$ \lVert \sigma^e = \tau^e \rVert = \bigwedge_{\pi} \bigl( \lVert \pi^e \in \sigma^e \rVert \Leftrightarrow \lVert \pi^e \in \tau^e \rVert \bigr) , $$
ここで、$\pi$ は $\operatorname{dom}(\sigma) \cup \operatorname{dom}(\tau)$ よりも優先され、$v \Leftrightarrow w$ は $(v \Rightarrow w) \wedge (w \Rightarrow v)$ になります。ここで、「$\le$」は @prop:fpax-bvm-equality のパート 5 であり、「$\ge$」は $e(r) \le \lVert \pi^e \in \sigma^e \rVert$ から $(\pi, r) \in \sigma$ まで保持されます。請求項 2 と仮説により、$e(p)$ は、すべての $\pi$ およびすべての $q \le p$ の場合に限り、右側より下にあります。$q \Vdash^* \pi \in \tau$ の場合に限り、$q \Vdash^* \pi \in \sigma$ になります。 This is the clause.

*Part 1 for formulas.* For $\wedge$ the claim is direct. For $\neg$ use claim 2 with $w = 0$: no $q$ has $e(q) \le 0$. $\forall x\, \varphi(x)$ の場合、この句はすべての $\mathbb{P}$ 名 $\rho$ を要求し、値はすべての $\mathbb{B}$ 名に一致します。 So we must show that each $\mathbb{B}$-name $\rho$ satisfies $\lVert \rho = (\rho_-)^e \rVert = 1$.私たちは誘導を使用します。 $(\pi, a) \in \rho$にしましょう。 $p$ と $e(p) \le a$ のそれぞれについて、$((\pi_-)^e, e(p))$ のペアは $(\rho_-)^e$ にあります。 The join of these $e(p)$ is $a$, so $a \le \lVert (\pi_-)^e \in (\rho_-)^e \rVert = \lVert \pi \in (\rho_-)^e \rVert$, by the hypothesis for $\pi$.逆に$e(p) \le a \le \lVert \pi \in \rho \rVert = \lVert (\pi_-)^e \in \rho \rVert$。したがって、両方の包含は値 $1$ を持ち、命題のパート 6 までに、名前 $\rho^e$ または $\mathbb{P}$ 名 $\rho$ に関する一致は同じになります。

*パート 2.* 値は、その下のすべての $e(p)$ の結合であり、パート 1 では、これらは $e(p)$ と $p \Vdash^* \varphi(\sigma)$ です。
:::

::: solution exr:fpax-union
$\upsilon = \{(\rho, a \wedge b) : (\pi, a) \in \sigma,\ (\rho, b) \in \pi\}$ にしましょう。 @lem:fpax-bounded および法律 $a \wedge \bigvee S = \bigvee \{a \wedge s : s \in S\}$ により、
$$ \lVert \exists y \in \sigma\ \xi \in y \rVert = \bigvee_{(\pi, a) \in \sigma} a \wedge \bigvee_{(\rho, b) \in \pi} b \wedge \lVert \xi = \rho \rVert = \bigvee_{(\pi, a) \in \sigma} \bigvee_{(\rho, b) \in \pi} a \wedge b \wedge \lVert \xi = \rho \rVert = \lVert \xi \in \upsilon \rVert . $$
これは各名前 $\xi$ に当てはまります。そのため、「$\upsilon$ は $\sigma$ の和集合です」という値は $1$ になります。
:::

::: solution exr:fpax-maximum
値 $\lVert \varphi(\tau) \rVert$ は、$\mathbb{B}$ のサブセットを形成します。選択公理に従って、それを $(v_\xi)_{\xi < \lambda}$ と書きます。各 $\xi$ に対して、値 $v_\xi$ を持つ最小レベルの名前 $\tau_\xi$ を選択します。 $v = \bigvee_\xi v_\xi = \lVert \exists x\, \varphi(x) \rVert$ とし、$a_\xi$ をヒントどおりにします。

$\eta < \xi$ には $a_\eta \wedge a_\xi \le v_\eta \wedge \neg v_\eta = 0$ があります。 $a_\xi$ の結合は $v$ です。そうでない場合は、$c = v \wedge \neg \bigvee_\xi a_\xi \ne 0$ とし、$\xi$ を $c \wedge v_\xi \ne 0$ と最小にします。それから、$c \wedge v_\xi \le a_\xi$、そして$c \wedge a_\xi = 0$、矛盾しています。

$\tau = \{(\pi, a_\xi \wedge b) : \xi < \lambda,\ (\pi, b) \in \tau_\xi\}$ にしましょう。私たちは$a_\xi \le \lVert \tau = \tau_\xi \rVert$を主張します。 $(\pi, b) \in \tau_\xi$ の場合は $a_\xi \wedge b \le \lVert \pi \in \tau \rVert$ があるため、$a_\xi \le \lVert \tau_\xi \subseteq \tau \rVert$ になります。次に、$\tau$ のエントリ $(\pi, a_\eta \wedge b)$ を取得します。 $\eta \ne \xi$の場合は$a_\xi \wedge a_\eta \wedge b = 0$。 $\eta = \xi$の場合は$a_\xi \wedge b \le \lVert \pi \in \tau_\xi \rVert$。ということで$a_\xi \le \lVert \tau \subseteq \tau_\xi \rVert$。

@prop:fpax-bvm-equality、$a_\xi = a_\xi \wedge v_\xi \le \lVert \varphi(\tau) \rVert$ のパート 6 により、各 $\xi$ に対応します。つまり、$v \le \lVert \varphi(\tau) \rVert \le v$。
:::

::: solution exr:fpax-con
タイプ `ZFSet.{0}` は `Type 1` にあります。証明にはこの宇宙が使用されます。 @thm:inc-second says that ZFC does not prove the consistency of ZFC, if ZFC is consistent. It says nothing about stronger theories, and Lean with its universes is stronger. In the same way ZFC with an inaccessible cardinal $\kappa$ proves that ZFC is consistent, by the model $V_\kappa$.

The theorem also holds for Lean itself: if Lean is consistent, then it does not prove its own consistency. Each proof in Lean uses finitely many universes, and a theory with one more universe can show that this part is consistent. So for each $n$ the first $n$ universes can be handled, but not all of them at once.
:::

::: solution exr:fpax-atomic
For subsets of $I$ we have: $i \in \bigvee S$ if and only if $i$ is in some member of $S$, and $i \in (v \Rightarrow w)$ if and only if $i \in v$ implies $i \in w$.大会でも同様です。

*Atomic formulas.* By induction on the levels, $i \in \lVert \pi \in \tau \rVert$ if and only if there is $(\rho, B) \in \tau$ with $i \in B$ and $\pi_i = \rho_i$, so if and only if $\pi_i \in \tau_i$. Next, $i \in \lVert \sigma \subseteq \tau \rVert$ if and only if for each $(\pi, A) \in \sigma$ with $i \in A$ we have $\pi_i \in \tau_i$, so if and only if $\sigma_i \subseteq \tau_i$.

*式。* $\to$ の場合は、上記のルールを使用します。 $\forall x\, \varphi(x)$ の場合、各名前 $\rho$ に対して $\varphi(\rho_i)$ が true の場合にのみ、値に $i$ が含まれます。各セット $x$ は、$\rho_i$ と $\rho = \check{x}$ の形式になります。したがって、これは、$\varphi(x)$ がすべてのセット $x$ に対して true であることを示します。これはスキーマであり、$\varphi$ ごとに 1 つの定理です。

したがって、名前のない文は、$\mathbf{V}$ が true の場合は $I = 1$ という値を持ち、そうでない場合は $\emptyset = 0$ になります。特にこれは CH に当てはまります。このような代数では、$\mathbf{V}$ のコピー $\lvert I \rvert$ が並べて与えられますが、それらのどれにも新しいことは何も当てはまりません。
:::

::: solution exr:fpax-foundation
公理によれば、空ではない各セット $x$ には要素 $y$ があり、$x$ には要素がありません。 $\sigma$ を名前とし、$c$ を「$\sigma$ には要素があり、各 $y \in \sigma$ には $z \in \sigma$ を持つ $z \in y$ が存在する」というステートメントの値とします。 $c = 0$を表示します。

$c \ne 0$ と仮定します。次に $c \le \bigvee_\pi \lVert \pi \in \sigma \rVert$ ということで、$c \wedge \lVert \pi \in \sigma \rVert \ne 0$ が付いた $\pi$ という名前になります。最小レベルの $\pi$ を取り、$d = c \wedge \lVert \pi \in \sigma \rVert$ にします。声明の 2 番目の部分と @lem:fpax-bounded によって、
$$ d \le \lVert \exists z \in \pi\ z \in \sigma \rVert = \bigvee_{(\rho, b) \in \pi} b \wedge \lVert \rho \in \sigma \rVert . $$
したがって、$d \wedge \lVert \rho \in \sigma \rVert \ne 0$ を含む $\rho \in \operatorname{dom}(\pi)$ があります。次に $c \wedge \lVert \rho \in \sigma \rVert \ne 0$ ですが、$\rho$ のレベルは $\pi$ のレベルよりも小さくなります。これは矛盾です。証明では、順序数の空でない各クラスが最小要素を持ち、各名前がレベルを持つという形式で、$\mathbf{V}$ の基礎を使用します。
:::

::: solution exr:fpax-ultrafilter
@prop:fpax-bvm-equality により、$\sim$ は同値関係となり、名前を同等の名前に置き換えても $E$ は変わりません。したがって、$\sim$ は平等の役割を果たすことができます。

各式について次のように示します。 $\varphi(\sigma)$ は、$\lVert \varphi(\sigma) \rVert \in U$ の場合にのみ、構造内で true になります。原子式の場合、これが定義です。限外フィルターには $v$ と $\neg v$ のいずれか 1 つが含まれますが、両方が含まれる場合にのみ $v \wedge w$ が含まれます。これは、$\neg$ と $\wedge$ の手順を示します。 $\exists x\, \varphi(x)$ の場合、値 $v$ が $U$ にあるとします。最大原理により、$\lVert \varphi(\tau) \rVert = v \in U$ を含む $\tau$ という名前が存在するため、この記述は構造内で true になります。 $U$ にはそれに含まれる結合のメンバーが含まれる必要がないため、ここで原則が必要になります。逆に、$\lVert \varphi(\tau) \rVert \in U$ は $\exists x\, \varphi(x)$ の値を下回ります。

したがって、セクション 12.6 の代数では、ZFC の公理はすべて構造内で真であり、CH は構造内で偽です。これもまたスキーマです。

関係 $E$ は十分な根拠がある必要はありません。 $(a_n)_{n \in \omega}$ をゼロ以外の、結合 $1$ を持つペアごとに素な要素とし、$U$ に $a_n$ を含めないようにします。 $\neg a_n$ の有限会合は $0$ ではないため、このような $U$ が存在します。 $j \in \omega$の場合は$\nu_j = \{(\check{k}, \bigvee_{n > k + j} a_n) : k \in \omega\}$とします。 $n \ge j$ には、$m = n - j$ を備えた $a_n \le \lVert \nu_j = \check{m} \rVert$ があります。したがって、$n > j$ には $a_n \le \lVert \nu_{j+1} \in \nu_j \rVert$ があります。これらの$a_n$を結合したものが$\neg (a_0 \vee \cdots \vee a_j) \in U$です。したがって、すべての $j$ に対して $\nu_{j+1} \mathrel{E} \nu_j$ となり、無限降順チェーンになります。
:::

::: solution exr:fpax-replacement
1. $(F(x_i))_{i : \alpha}$ の木を取ります。インデックス タイプ $\alpha$ があるため、$\mathcal{U}$ 上のツリーになります。 $u$ を $x$ の要素とする。すると、$u$ はいくつかの $x_i$ の集合であり、$f(u)$ は $F(x_i)$ の集合です。 $u$ が別のツリー $t$ のセットでもある場合、$t$ と $x_i$ はセットとして等しく、$F(t)$ と $F(x_i)$ も同様です。したがって、新しいツリーのセットには、要素 $f(u)$ と $u \in x$ が正確に含まれます。何も選ばれませんでした。
2. $i : \alpha$ の場合、$T_i$ をセットが $f(u)$ であるすべてのツリーのタイプとし、$u$ は $x_i$ のセットとします。各 $T_i$ は空ではありません。選択公理により、$i$ ごとに $T_i$ 内のツリー $y_i$ を与える関数があります。ツリー $(y_i)_{i : \alpha}$ には、$x$ のイメージがセットになっています。
3. 各 $i$ に対して $T_i$ にツリーがあることがまだわかっています。ただし、インデックス タイプ $\alpha$ のツリーは、$\alpha$ の *関数* です。 Lean では、「$i$ ごとに $y$ がある」というステートメントにはそのような関数は含まれません。これは、1 つのステートメントのすべての証明が等しいものとしてカウントされるためです。 Aczel の作品 [@aczel1978] の型理論では、「各 $i$ に対して $y$ が存在する」という証明は、値として $y$ を持つ関数です。そこでは、インデックス タイプの選択が定理になります。 Werner [@werner1997] は、彼のモデルの Coq の型理論に選択公理を追加しました。
4. 1 つの答えは次の公理です。 $\alpha$ を $\mathcal{U}$ の型とし、型 $T_i$ を空ではないものとします。次に、$\mathcal{U}$ の型 $\beta$、$\beta$ から $\alpha$ への関数 $g$、および各 $j : \beta$ の $T_{g(j)}$ で $y_j$ を与える関数があります。各 $i$ は $g(j)$ であるため、ツリー $(y_j)_{j : \beta}$ には $x$ のイメージがセットとして含まれます。この公理は、同じ $T_i$ から複数の要素を取得する場合があります。したがって、決定する必要はなく、コレクションが $\mathcal{U}$ 内に留まるようにすることのみを要求します。これは集合論における集合の公理に近いものです。
:::

::: solution exr:fpax-table
$256^2 = 65{,}536$ のペアがあります。値 $0$、$a$、$b$、および $1$ は、$24{,}336$、$15{,}600$、$15{,}600$、および $10{,}000$ 回発生します。 `examples/F9/boolean` のテストはテーブルを計算します。 $16$クラスがあります。

*理由* 名前は、値 $1$ まで、ワールド $a$ および $b$ のセットによって決定されます。各ワールドで、セットは $\{\emptyset, 1\}$ の 4 つのサブセットの 1 つです。したがって、$4 \cdot 4 = 16$ クラスがあります。 $a$ の世界では、$\{(\emptyset, v)\}$ という名前は、$v = a, 1$ の場合は $1$、$v = 0, b$ の場合は $\emptyset$ になります。したがって、関数 $N_1 \to \mathbb{B}$ は、この世界では、$16$ の場合の $1$、$3$、$3$、および $9$ の 4 つのサブセットを与えます。 $256$ のケースの $1 + 9 + 9 + 81 = 100$ では、この世界では 2 つの名前が同じです。 2 つの世界は独立しています。したがって、値 $1$ は $100 \cdot 100$ 回発生し、$a$ と $b$ はそれぞれ $100 \cdot 156$ 回発生し、$0$ は $156 \cdot 156$ 回発生します。
:::

::: solution exr:fpax-delta-pairs
*ケース 1.* 数え切れないほど多くのメンバーに $x$ が含まれている点があります。 $D$ をこれらのメンバーの家族とする。両方に $x$ を含む 2 つの要素を含む 2 つの異なるセットには、交差 $\{x\}$ があります。したがって、$D$ は、ルート $\{x\}$ を持つΔシステムです。

*ケース 2.* 各ポイントは、数え切れないほど多くのメンバーのみにあります。 Zorn の補題により、ペアごとに素なメンバーの最大族 $D$ を考えます。 $D$ が可算であれば、$D$ の和集合も可算となり、可算的に多くのメンバーのみがそれに適合します。したがって、一部のメンバー $A$ は $D$ のすべてのメンバーから切り離され、$D \cup \{A\}$ はより大きなファミリーになります。したがって、$D$ は不可算であり、そのルートは $\emptyset$ です。

```lean
import Mathlib.Order.Zorn
import Mathlib.Data.Set.Countable
import Mathlib.Data.Set.Pairwise.Lattice

theorem delta_pairs {α : Type*} [DecidableEq α] (F : Set (Finset α)) (hF : ¬ F.Countable)
    (h2 : ∀ A ∈ F, A.card = 2) :
    ∃ R, ∃ D ⊆ F, ¬ D.Countable ∧ ∀ A ∈ D, ∀ B ∈ D, A ≠ B → A ∩ B = R := by
  by_cases h : ∃ x, ¬ {A ∈ F | x ∈ A}.Countable
  · obtain ⟨x, hx⟩ := h
    refine ⟨{x}, {A ∈ F | x ∈ A}, fun A hA => hA.1, hx, fun A hA B hB hAB => ?_⟩
    have hsub : {x} ⊆ A ∩ B := by simp [hA.2, hB.2]
    refine (Finset.eq_of_subset_of_card_le hsub ?_).symm
    by_contra! hc
    have hA2 := h2 A hA.1
    have hB2 := h2 B hB.1
    have e₁ := Finset.eq_of_subset_of_card_le (Finset.inter_subset_left (s₁ := A) (s₂ := B))
      (by simp at hc; omega)
    have e₂ := Finset.eq_of_subset_of_card_le (Finset.inter_subset_right (s₁ := A) (s₂ := B))
      (by simp at hc; omega)
    exact hAB (e₁.symm.trans e₂)
  · have h : ∀ x, {A ∈ F | x ∈ A}.Countable := fun x => not_not.1 fun hx => h ⟨x, hx⟩
    obtain ⟨D, hD⟩ := zorn_subset {D | D ⊆ F ∧ D.PairwiseDisjoint id} fun c hc hch =>
      ⟨⋃₀ c, ⟨Set.sUnion_subset fun s hs => (hc hs).1,
        (Set.pairwiseDisjoint_sUnion hch.directedOn).2 fun s hs => (hc hs).2⟩,
        fun s => Set.subset_sUnion_of_mem⟩
    refine ⟨∅, D, hD.prop.1, fun hDc => ?_, fun A hA B hB hAB =>
      Finset.disjoint_iff_inter_eq_empty.1 (hD.prop.2 hA hB hAB)⟩
    have hU : (⋃ A ∈ D, ⋃ x ∈ A, {B ∈ F | x ∈ B}).Countable :=
      hDc.biUnion fun A _ => A.countable_toSet.biUnion fun x _ => h x
    obtain ⟨A, hA, hAU⟩ := Set.not_subset.1 fun hs => hF (hU.mono hs)
    have disj : ∀ B ∈ D, ∀ x ∈ B, x ∉ A := fun B hB x hxB hxA =>
      hAU (Set.mem_biUnion hB (Set.mem_biUnion hxB ⟨hA, hxA⟩))
    have hAD : A ∈ D := hD.le_of_ge ⟨Set.insert_subset hA hD.prop.1,
      hD.prop.2.insert fun B hB _ => Finset.disjoint_right.2 (disj B hB)⟩
      (Set.subset_insert A D) (Set.mem_insert A D)
    obtain ⟨x, hx⟩ := Finset.card_pos.1 (by rw [h2 A hA]; exact Nat.two_pos)
    exact disj A hAD x hx hx
```
:::
