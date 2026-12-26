---
title: 結合、論理和、虚偽
---

このセクションでは、他の接続詞を対応関係に追加します。Leanは、F4 が使用した名前と同じ用語を書きます。

## 用語形成者としてのルール

F2 (@def:pnd-rule) の規則は @fig:pnd-rule-chart の規則であり、積と和の入力規則は @sec:stlc-rules の規則です。 $A \times B$ の場合は $A \wedge B$、$A + B$ の場合は $A \vee B$ と書くと、ロジックの各ルールは、用語が消去された型付けルールになります。

| F2のルール |結論の用語 |敷地内では |
| --- | --- | --- |
|ラベル $n$ を持つ仮定 $A$ | | |
| ${\to}\mathrm{I}^{n}$ | $\lambda x_n{:}A.M$ | |
| ${\to}\mathrm{E}$ | $M N$ | $M : A \to B$、$N : A$ |
| ${\wedge}\mathrm{I}$ | $\langle M, N \rangle$ | $M : A$、$N : B$ |
| ${\wedge}\mathrm{E}$、左 | $\operatorname{fst} M$ | |
| ${\wedge}\mathrm{E}$、右 | $\operatorname{snd} M$ | |
| ${\vee}\mathrm{I}$、左 | $\operatorname{inl}_B M$ | |
| ${\vee}\mathrm{I}$、右 | $\operatorname{inr}_A M$ | |
| ${\vee}\mathrm{E}^{m,n}$ | $\operatorname{case} M \operatorname{of} \operatorname{inl} x_m \Rightarrow N_1 \mid \operatorname{inr} x_n \Rightarrow N_2$ | $M : A \vee B$、$N_1 : C$、$N_2 : C$ |
| ${\bot}\mathrm{E}$ | $\operatorname{abort}_A M$ | |
| RAA |なし | |

ルール ${\vee}\mathrm{E}$ は 2 セットの仮定を解消します。最初の $C$ の導出では、$m$ というラベルが付いた $A$ の導出が行われ、2 番目の導出では、$n$ というラベルが付いた $B$ の導出が行われます。 case 項は、同じ方法で 2 つの変数 ($N_1$ の $x_m$ と $N_2$ の $x_n$) をバインドします。

タイプ $\bot$ には、それ自体の項フォーマーがなく、それを生成するリダクションもありません。空のタイプです。 $\operatorname{abort}_A M$ という用語は、$\bot$ の証明 $M$ が任意の式 $A$ の証明にできることを示しています。 @sec:cuho-normalization が証明しているように、$\bot$ にはクローズドタームがないため、空のコンテキストではこれが発生することはありません。

RAAには任期というものはありません。単純型微積分の項には $\neg\neg p \to p$ 型はなく、@sec:cuho-inhabitation と @sec:cuho-kripke はこれを 2 つの方法で証明します。

## 証明の事例

@sec:cuho-correspondence における @prop:cuho-proof-to-term の証明により、含意の事例が示されました。新しいケースは表の後に続きますが、そのうちの 2 つを示します。

$D$ が ${\vee}\mathrm{E}^{m,n}$ で終わる場合、その前提導出 $A \vee B$ の $D_0$、$C$ の $D_1$、および $C$ の $D_2$ は、帰納法仮説により項 $M$、$N_1$、および $N_2$ を与えます。ラベル $m$ を持つ $D_1$ の開いた仮定には式 $A$ があるため、$N_1$ はコンテキスト $\Delta, x_m : A$ に入力され、$\Delta, x_n : B$ では同様に $N_2$ と入力されます。弱体化と大文字小文字の入力ルールは $\Delta \vdash \operatorname{case} M \operatorname{of} \operatorname{inl} x_m \Rightarrow N_1 \mid \operatorname{inr} x_n \Rightarrow N_2 : C$ になります。逆の方向では、格項は 2 つのバインドされた変数のラベルを持つルール ${\vee}\mathrm{E}$ になります。

$D$ が ${\bot}\mathrm{E}$ で終わり、結論が $A$ の場合、$\bot$ の前提導出により $\Delta \vdash M : \bot$ が得られ、項のルール ${\bot}\mathrm{E}$ により $\Delta \vdash \operatorname{abort}_A M : A$ が得られます。 ${\wedge}\mathrm{I}$、${\wedge}\mathrm{E}$、${\vee}\mathrm{I}$の場合は放電がなく、${\to}\mathrm{E}$の場合と同様です。したがって、@prop:cuho-proof-to-term と @thm:cuho-curry-howard はすべての接続詞に当てはまります。

## 3つの抽出

F2 パッケージはルールを `andI`、`andE1`、`andE2`、`orI1`、`orI2`、`orE`、`botE` として書き込み、`Extract` にはそれぞれのケースがあります。その形式の 3 つの派生と `Extract` が提供する用語を次に示します。

```text
(impI 1 {(p ∨ q) → (q ∨ p)} (orE 2 3 {q ∨ p} (hyp 1 {p ∨ q})
  (orI2 {q ∨ p} (hyp 2 {p})) (orI1 {q ∨ p} (hyp 3 {q}))))
λx1:p ∨ q.case x1 of inl x2 ⇒ inr[q] x2 | inr x3 ⇒ inl[p] x3 : p ∨ q → q ∨ p

(impI 1 {((p → q) ∧ (q → r)) → (p → r)} (impI 2 {p → r} (impE {r}
  (andE2 {q → r} (hyp 1 {(p → q) ∧ (q → r)}))
  (impE {q} (andE1 {p → q} (hyp 1 {(p → q) ∧ (q → r)})) (hyp 2 {p})))))
λx1:(p → q) ∧ (q → r).λx2:p.snd x1 (fst x1 x2) : (p → q) ∧ (q → r) → p → r

(impI 1 {p → (¬p → q)} (impI 2 {¬p → q} (botE {q} (impE {⊥} (hyp 2 {¬p}) (hyp 1 {p})))))
λx1:p.λx2:¬p.abort[q] (x2 x1) : p → ¬p → q
```

1 つ目は、バインドされた変数の名前として ${\vee}\mathrm{E}$ のラベル $2$ および $3$ を使用した合計に関する第 2 章のスワップです。 2番目は次のようになります。 $p \to q$ の証明と $q \to r$ の証明のペア $x_1$、および $p$ の証明 $x_2$ が与えられた場合、前半を $x_2$ に適用し、後半を結果に適用します。 3 番目は、項としての F2 の ex false quodlibet ルールです。$x_1$ に適用される $x_2$ は $\bot$ の証明であり、中止すると $q$ の証明になります。

## Leanでも同じ用語

F4 は命題をタイプ (@def:typ-propositions-as-types) として読み取り、各証明を項 (@def:tac-proof-term) として保存しました。Leanでは、`A ∧ B` は、コンストラクター `And.intro` とプロジェクション `And.left` および `And.right` を備えた構造 `And A B` であり、`h.1` および `h.2` と書かれます。論理和 `A ∨ B` は、コンストラクター `Or.inl` および `Or.inr` とエリミネーター `Or.elim` を備えた `Or A B` です。命題 `False` にはコンストラクターがなく、エリミネーター `False.elim` があり、`¬A` は `A → False` として定義されます。コマンド

```lean
#check @And.intro
#check @Or.elim
#check @False.elim
#check @absurd
```

これらの用語形成子の種類を出力します。

```text
@And.intro : ∀ {a b : Prop}, a → b → a ∧ b
@Or.elim : ∀ {a b c : Prop}, a ∨ b → (a → c) → (b → c) → c
@False.elim : {C : Sort u_1} → False → C
@absurd : {a : Prop} → {b : Sort u_1} → a → ¬a → b
```

`Or.elim h f g` は関数として与えられた 2 つの分岐を持つ格項であり、`absurd a na` は 3 番目の抽出の項 $\operatorname{abort}_B(na\,a)$ です。上記の 3 つの用語と、@sec:cuho-bhk からの $\neg\neg(A \vee \neg A)$ の用語は、次の名前のLean用語です。

```lean
variable (A B C : Prop)
example : A ∨ B → B ∨ A := fun h => h.elim (fun a => Or.inr a) (fun b => Or.inl b)
example : (A → B) ∧ (B → C) → A → C := fun h a => h.2 (h.1 a)
example : A → ¬A → B := fun a na => absurd a na
example : ¬¬(A ∨ ¬A) := fun k => k (Or.inr (fun a => k (Or.inl a)))
```

Leanはそれらをそれぞれチェックします。バインダーにはコロンの後の型から取得する型は必要ありません。また、予想される型から合計の不足している半分を取得するため、`Or.inl` と `Or.inr` にも型は必要ありません。

タイプ `And`、`Or`、および `False` は、Lean には組み込まれていません。これらは帰納型であり、第 8 章によってライブラリで定義されており、そのエリミネーターはその章のリカーサーです。定理はその項を保存し、`#print` はそれを示します。 `theorem syl : (A → B) → (B → C) → A → C := fun f g a => g (f a)` の場合、`#print syl` は `fun A B C f g a => g (f a)` を与え、`#print axioms syl` は公理に依存しないことを示します。

::: check chk:cuho-connectives
1. 導出`(impI 1 {(p ∧ q) → p} (andE1 {p} (hyp 1 {p ∧ q})))`の証明項を与えてください。
2. $(p \vee q \to r) \to (p \to r) \wedge (q \to r)$ 型の閉じた項を与えます。
3. Lean では、`h.1`、`Or.inl`、`False.elim` のどれを左側の ${\vee}\mathrm{I}$ に使用し、どれを ${\bot}\mathrm{E}$ に使用しますか?
:::
