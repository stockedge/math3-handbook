---
title: 小さなプロジェクト
---

このセクションでは、Lean で圏論の小さな部分を最初から構築します。 2 つの有限ポーズセットを使用し、モノトーン マップを関手に変換し、ガロア接続を付加関数に変換し、三角形の恒等式をチェックします。

## 2 つの有限のポーズセット

タイプ `Fin n` には、要素として番号 $0, 1, \dots, n - 1$ があり、サイズ順に並べられます。 @prop:ctml-preorder-thin、`Fin 4` および `Fin 8` は、各ペア $i \le j$ に対して 1 つの射 `i ⟶ j` を持つカテゴリであるため、$10$ および $36$ 射を持ちます。このプロジェクトでは、2 倍になるマップと 2 倍になるマップを使用します。
```lean
def dbl (i : Fin 4) : Fin 8 := ⟨2 * i.val, by omega⟩
def half (j : Fin 8) : Fin 4 := ⟨j.val / 2, by omega⟩
```
`Fin n` の要素は、$n$ 未満であることが証明された数値であり、戦術 `omega` は境界 $2i < 8$ および $\lfloor j/2 \rfloor < 4$ を証明します。自然数の割り算`j.val / 2`は切り捨てになります。

## 単調マップは関手です

プレオーダー間の関手は各射 `i ⟶ j` を射 `f i ⟶ f j` に送信するため、`i ≤ j` の場合は常に `f i ≤ f j` が必要です。関手の 2 つの公理は事前順序の射の間の方程式であり、これらは @prop:ctml-preorder-thin によって成り立ちます。

::: proposition prop:ctml-functor-monotone (単調マップはファンクターです)
`α`と`β`をプレオーダー、`f : α → β`をモノトーンとします。 `h` を `f` が単調であることの証明とします。次に、`Monotone.functor h : α ⥤ β` は、射 `i ⟶ j` を射 `f i ⟶ f j` に送信する `obj = f` を持つ関手です。
:::

::: proof
射 `i ⟶ j` は `leOfHom` により `i ≤ j` を与え、したがって `h` は `f i ≤ f j` を与え、`homOfLE` は射 `f i ⟶ f j` を与えます。公理 `map_id` と `map_comp` は 2 つの射 `f i ⟶ f k` を比較し、これらのいずれか 2 つは等しいです。
:::

::: lean prop:ctml-functor-monotone
:::

$\mathbb{N}$ の後継製品はその一例です。補題 `Nat.succ_le_succ` は $m \le n$ を $m + 1 \le n + 1$ に変換するため、単調性を証明します。
```lean
def succF : ℕ ⥤ ℕ := Monotone.functor (f := Nat.succ) (fun _ _ h => Nat.succ_le_succ h)
example : succF.obj 3 = 4 := rfl
```
マップ `dbl` と `half` も単調なので、関手 `Fin 4 ⥤ Fin 8` と `Fin 8 ⥤ Fin 4` が与えられます。 3 番目の例は床 $\mathbb{Q} \to \mathbb{Z}$ で、モノトーンです。

## ガロア結合は付加です

Mathlib では、`GaloisConnection l u` は、すべての `a` および `b` に対して `l a ≤ b ↔ a ≤ u b`、下位随伴 `l` および上位随伴 `u` に対して条件 @eq:adj-galois を示します。証明 `gc.monotone_l` と `gc.monotone_u` は、`l` と `u` が単調であるため、@prop:ctml-functor-monotone による関手であることを示しています。

::: theorem thm:ctml-galois-adjunction (ガロア結合は付加です)
`α` と `β` を予約注文とし、`gc : GaloisConnection l u` とします。次に、`gc.adjunction : gc.monotone_l.functor ⊣ gc.monotone_u.functor` は付属物です。
:::

::: proof
@prop:ctml-preorder-thin により、タイプ `l a ⟶ b` は、`l a ≤ b` の場合は 1 つの要素を持ち、それ以外の場合は要素を持ちません。タイプ `a ⟶ u b` には、`a ≤ u b` の場合は 1 つの要素があり、それ以外の場合は要素がありません。ガロア接続により、2 つの条件は同等であるため、2 つの型の間には全単射が存在します。 `Adjunction.mkOfHomEquiv` の自然性方程式は、同じソースとターゲットを持つプレオーダーの 2 つの射を比較するため、これらの式が成り立ちます。 Mathlib はこの方法で `gc.adjunction` をビルドします。
:::

::: lean thm:ctml-galois-adjunction
:::

`dbl` および `half` の場合、ガロア接続では、$i \le \lfloor j/2 \rfloor$ のときに $2i \le j$ と正確に示されます。戦略 `omega` は、定義が解明されるとそれを証明します。
```lean
theorem gc : GaloisConnection dbl half := by
  intro i j
  simp only [dbl, half, Fin.le_iff_val_le_val]
  omega

def adjDH : gc.monotone_l.functor ⊣ gc.monotone_u.functor := gc.adjunction
```
補題 `Fin.le_iff_val_le_val` は、`Fin n` の `i ≤ j` を同じ自然数の不等式に変換します。 Mathlib のさらに 2 つのガロア結合も同様に付加を与えます。 1 つ目は `Int.gc_coe_floor` です。有理数 $x$ と整数 $n$ の場合、$n \le \lfloor x \rfloor$ の場合は $n \le x$ になります。 2 つ目は `Set.image_preimage` です。マップ $f$ の場合、画像 $f(A)$ は、$A$ が $f^{-1}(B)$ にあるときとまったく同じときに $B$ にあります。

## トライアングルのアイデンティティ

$i$ における `adjDH` の単位は射 $i \to \lfloor 2i/2 \rfloor = i$ であり、$j$ における単位は射 $2 \lfloor j/2 \rfloor \to j$ です。単位は単位であり、$j$ が偶数の場合、単位は単位です。 @fig:ctml-project は 2 つの関手を描画します。

::: figure fig:ctml-project {fig=f6-ctml-project width=0.95}
セクションのプロジェクト。左: 2 つのチェーンとしてのポーズセット `Fin 4` と `Fin 8`。`dbl` は $i$ を $2i$ に送信し、`half` は $j$ を $\lfloor j/2 \rfloor$ に送信します。右: 指数 $2 \lfloor j/2 \rfloor \le j$、偶数 $4$ の恒等式 $j$、および $4$ 奇数 $j$ の厳密な不等式。プログラムは、すべての $32$ ペアについて、$i \le \lfloor j/2 \rfloor$ のときに $2i \le j$ であることを正確にチェックします。
:::

三角形恒等式は、同じソースとターゲットを持つプレオーダーの 2 つの射の間の方程式であるため、@prop:ctml-preorder-thin によって成立します。 Lean では、`Subsingleton.elim` がそれを証明しています。
```lean
example (j : Fin 8) : adjDH.unit.app (half j) ≫ (gc.monotone_u.functor).map (adjDH.counit.app j)
    = 𝟙 (half j) := Subsingleton.elim _ _

example (i : Fin 4) : half (dbl i) = i := by
  ext
  simp only [dbl, half]
  omega
```
2 番目の例は、単位の背後にある事実です。2 倍にした後に半分にすると、$i$ が返されます。したがって、単位は同型であり、`dbl` は `Fin 4` を偶数として `Fin 8` に埋め込みます。 $j$ のカウントは、最大で $j$ の最大の偶数を選択します。

## 構造体とクラス {#sec:ctml-link-f4 link=F4}

このセクションはその章を F4 にリンクしており、本の残りの部分はそれに依存しません。 F4 はLeanで構造、クラス、インスタンスを教え、1 つの構造がデータと証明を保持するときの概念 [[bundled-structural|bundled]] と名付けます (@def:cls-bundled)。 @sec:ctml-bundled のカテゴリでは、この考え方が 2 回適用されます。 `GrpCat` の射は、F4 がバンドルと呼ぶ準同型 `A →* B` を保持し、`GrpCat` のオブジェクトは、クラス `Group` のインスタンスを持つ型を保持します。 F4 の強制法は、オブジェクトからそのキャリアへ、射からその関数への @sec:ctml-bundled の変換です。クラス `Category` は F4 の意味でのクラスであり、Lean は F4 の検索によってそのインスタンスを見つけます。

::: check chk:ctml-project
1. $j = 5$ および $j = 6$ における `adjDH` のカウント射は何ですか?
2. `half` も、何らかのマップ `Fin 4 → Fin 8` の下位随伴物ですか?
3. なぜ `Subsingleton.elim` は `adjDH` のすべての三角形の同一性を証明するのでしょうか?
:::
