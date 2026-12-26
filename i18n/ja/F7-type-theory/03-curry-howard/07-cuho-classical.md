---
title: 古典的なロジックと制御
---

直観主義的論理は古典論理の一部であり、定理が少なくなります。このセクションでは、翻訳によって古典論理を含む論理として逆に読むこともできることを示します。次に、RAA の証明項が何をする必要があるか、そして代わりに Lean が何をするかを示します。

## 二重否定の翻訳

古典的には、$\neg\neg A$ と $A$ は同等ですが、直感的には $\neg\neg A$ の方が弱いです。これは、$A$ が反駁できないと言っており、$A$ の構造があるということではありません。翻訳では、古典的な推論で二重否定が必要な場所で式に二重否定が挿入されます。

::: definition def:cuho-negative (否定的な翻訳)
式 $A$ の **負の変換** $A^{\mathrm{N}}$ は、$A$ の帰納法によって定義されます。
$$ \begin{gathered} p^{\mathrm{N}} = \neg\neg p, \qquad \bot^{\mathrm{N}} = \bot, \qquad (A \wedge B)^{\mathrm{N}} = A^{\mathrm{N}} \wedge B^{\mathrm{N}}, \\ (A \to B)^{\mathrm{N}} = A^{\mathrm{N}} \to B^{\mathrm{N}}, \qquad (A \vee B)^{\mathrm{N}} = \neg(\neg A^{\mathrm{N}} \wedge \neg B^{\mathrm{N}}). \end{gathered} $$
式のセット $\Gamma$ の場合、$\Gamma^{\mathrm{N}}$ はその式の翻訳のセットです。
:::

::: lean def:cuho-negative
:::

変換では $\wedge$ と $\to$ が保持され、結果には $\vee$ が含まれません。論理和は、2 つの側の両方を反駁することはできないという声明になります。これは、どちらの側が正しいかについての主張がない $\vee$ の古典的な意味です。 $\neg A$は$A \to \bot$なので$(\neg A)^{\mathrm{N}} = \neg A^{\mathrm{N}}$。ゲーデルとゲンツェンは 1933 年 [@sorensen2006] に独自に翻訳を発見しました。パッケージはそれを計算します。

```go file=examples/F7/cuho/kripke.go region=cuho-negative
// Negative gives the double negation translation of Gödel and Gentzen: p becomes ¬¬p, ⊥ stays, ∧ and → are kept,
// and A ∨ B becomes ¬(¬A' ∧ ¬B'), where A' and B' are the translations of A and B.
func Negative(a *Prop) *Prop {
    switch a.Kind {
    case Atom:
        return Not(Not(a))
    case Bot:
        return a
    case Imp:
        return Im(Negative(a.A), Negative(a.B))
    case And:
        return Cj(Negative(a.A), Negative(a.B))
    }
    return Not(Cj(Not(Negative(a.A)), Not(Negative(a.B))))
}
```

除外された中間の $p \vee \neg p$ の翻訳は $\neg(\neg\neg\neg p \wedge \neg\neg\neg\neg p)$ であり、@sec:cuho-inhabitation の検索でこの用語が見つかります。
$$ \begin{aligned} &\lambda x_1{:}\neg\neg\neg p \wedge \neg\neg\neg\neg p.\operatorname{fst} x_1 \\ &\quad (\lambda x_2{:}\neg p.x_2(\operatorname{abort}_p(\operatorname{snd} x_1 (\lambda x_3{:}\neg\neg p.x_3(\lambda x_4{:}p.x_2 x_4))))). \end{aligned} $$
$\neg\neg p \to p$ の翻訳は $\neg\neg\neg\neg p \to \neg\neg p$ で、用語は $\lambda x_1{:}\neg\neg\neg\neg p.\lambda x_2{:}\neg p.x_2(\operatorname{abort}_p(x_1(\lambda x_3{:}\neg\neg p.x_3(\lambda x_4{:}p.x_2 x_4))))$ です。

翻訳を機能させるためのステップは、二重否定に関する補題です。式 $B$ は、$\vdash_{\mathrm{i}} \neg\neg B \to B$ の場合に *安定* します。

::: lemma lem:cuho-stable (安定性)
すべての式 $A$ について、変換 $A^{\mathrm{N}}$ は安定しています。
:::

::: proof
$A$ の誘導により。短い用語で 3 つの事実を使用します。$\vdash_{\mathrm{i}} \neg\neg\neg C \to \neg C$、$\lambda k.\lambda c.k(\lambda j.j\,c)$ 著。 $\vdash_{\mathrm{i}} \neg\neg(C \wedge D) \to \neg\neg C$、$D$ も同様です。そして$\vdash_{\mathrm{i}} \neg\neg(C \to D) \to C \to \neg\neg D$。

変数の場合、$p^{\mathrm{N}} = \neg\neg p$ は否定であり、すべての否定 $\neg C$ は最初の事実によって安定します ($C = \neg p$ の場合は $\neg\neg\neg\neg p \to \neg\neg p$)。論理和の翻訳も否定なので安定しています。 $\bot$ の場合、$\lambda k{:}\neg\neg\bot.k(\lambda x{:}\bot.x)$ という用語のタイプは $\neg\neg\bot \to \bot$ です。 $A \wedge B$ の場合、$\neg\neg(A^{\mathrm{N}} \wedge B^{\mathrm{N}})$ から 2 番目の事実により $\neg\neg A^{\mathrm{N}}$ と $\neg\neg B^{\mathrm{N}}$ が得られ、帰納仮説により $A^{\mathrm{N}}$ と $B^{\mathrm{N}}$ が得られます。 $A \to B$ の場合、$\neg\neg(A^{\mathrm{N}} \to B^{\mathrm{N}})$ と $A^{\mathrm{N}}$ から 3 番目の事実により $\neg\neg B^{\mathrm{N}}$ が得られ、帰納仮説により $B^{\mathrm{N}}$ が得られます。次に、${\to}\mathrm{I}$ が意味を示します。
:::

::: lean lem:cuho-stable
:::

::: proposition prop:cuho-double-negation (二重否定の翻訳)
古典論理では、$\Gamma^{\mathrm{N}} \vdash_{\mathrm{i}} A^{\mathrm{N}}$ の場合に限り、$\Gamma \vdash A$ となります。
:::

::: proof
$\Gamma^{\mathrm{N}} \vdash_{\mathrm{i}} A^{\mathrm{N}}$ の場合、古典論理では $\Gamma^{\mathrm{N}} \vdash A^{\mathrm{N}}$ になります。古典的に、$\neg\neg p$ は $p$ と同等であり、$\neg(\neg B \wedge \neg C)$ は $B \vee C$ と同等であるため、各式は式の帰納法による翻訳と同等です。したがって、$B \in \Gamma$ごとに$\Gamma \vdash B^{\mathrm{N}}$でカットし、$A^{\mathrm{N}} \vdash A$でカットすると$\Gamma \vdash A$になります。

逆に、$\Gamma$ からの $A$ の古典的な導出の帰納法によって、$\Gamma^{\mathrm{N}} \vdash_{\mathrm{i}} A^{\mathrm{N}}$ が示されます。 $\wedge$ および $\to$ の各ルールは、変換によってこれらの接続詞が保持されるため、同じルールに変換されます。仮定は仮定に変換されます。 ${\bot}\mathrm{E}$ の場合、${\bot}\mathrm{E}$ は $\bot^{\mathrm{N}} = \bot$ から $A^{\mathrm{N}}$ を与えます。他の 3 つのルールには作業が必要です。

${\vee}\mathrm{I}$: $A^{\mathrm{N}}$ から、$\lambda k.\operatorname{fst} k\,a$ という用語は、$A^{\mathrm{N}}$ の所定の証明である $a$ とともに、$\neg(\neg A^{\mathrm{N}} \wedge \neg B^{\mathrm{N}})$ を証明します。正しいルールでは $\operatorname{snd}$ を使用します。

${\vee}\mathrm{E}$: $\Gamma^{\mathrm{N}}$ と $A^{\mathrm{N}}$ および $B^{\mathrm{N}}$ からの $\neg(\neg A^{\mathrm{N}} \wedge \neg B^{\mathrm{N}})$ と $C^{\mathrm{N}}$ があります。 @lem:cuho-stable により、$\neg\neg C^{\mathrm{N}}$ を導き出すだけで十分です。 $\neg C^{\mathrm{N}}$ と仮定します。次に、$\neg A^{\mathrm{N}}$、$A^{\mathrm{N}}$ から $C^{\mathrm{N}}$ が得られるため、$\bot$ になります。同様に$\neg B^{\mathrm{N}}$。そしてこの 2 つのペアは最初の前提と矛盾します。したがって、${\to}\mathrm{I}$ は $\neg\neg C^{\mathrm{N}}$ になります。

RAA: $\Gamma$ と $\neg A$ から $\bot$ が得られます。したがって、帰納法仮説により、$\Gamma^{\mathrm{N}}$ と $(\neg A)^{\mathrm{N}} = \neg A^{\mathrm{N}}$ から $\bot$ になります。次に、${\to}\mathrm{I}$ は $\neg\neg A^{\mathrm{N}}$ を与え、@lem:cuho-stable は $A^{\mathrm{N}}$ を与えます。
:::

::: lean prop:cuho-double-negation
:::

この命題は古典論理を直観主義論理に埋め込みます。古典定理 $A$ は直観主義定理 $A^{\mathrm{N}}$ になり、何も失われません。 1 つの結果: 古典論理が $\bot$ を証明した場合、直観主義論理は $\bot^{\mathrm{N}} = \bot$ を証明することになりますが、@prop:cuho-consistency はこれを除外します。したがって、正規化定理も古典論理が一貫していることを証明します。

`TestNegative` は、$\vee$ を使用して 300 個のランダムな式に関する命題をチェックします。式がトートロジーである場合、@sec:cuho-inhabitation の検索により、翻訳には用語が含まれます。 F2 の完全性定理 (@thm:psc-completeness) により、トートロジーは古典的な導出を持つ公式になります。

## 対照としての古典的な証明

$\neg\neg A \to A$ の証明項は、$\neg A \to \bot$ 型の関数 $k$ を $A$ の証明に変えます。 λ 計算にはそのような用語はありませんが、プログラミング言語にはこの種の演算があります。 Scheme では、`call/cc f` は現在の継続、計算の残りを引数 $k$ として使用して $f$ を呼び出します。 $f$ が値 $a$ を指定して $k$ を呼び出すと、計算はジャンプして戻り、`call/cc f` が $a$ を返したかのように続行されます。 Griffin は、この演算を使用する型付き言語では、制御演算子の型が古典的な法則であることに気づきました。演算子 `call/cc` はパースの法則のタイプ $((A \to B) \to A) \to A$ を持ち、フェライゼンの演算子 $\mathcal{C}$ はタイプ $\neg\neg A \to A$ [@griffin1990] を持ちます。

## Leanがやっていること

Leanのロジックは古典的ですが、その型理論は古典的な証明に計算を与えるために変更されていません。除外された中間は `Classical.em : ∀ (p : Prop), p ∨ ¬p` です。これは、Leanが公理 `Classical.choice` と `propext` および `Quot.sound` から、ディアコネスクの議論 (@prop:tac-em-from-choice) によって証明した定理です。第 12 章ではその証拠が示されています。ルール RAA は `Classical.byContradiction : (¬p → False) → p` であり、Leanは同じ公理から証明します。これらの項は計算されません。公理は型を持つが定義のない定数です。これを使用する項は、Leanがそれを削減するとスタックします。変数に適用される $\operatorname{abort}$ のステップがないのと同様に、`Classical.choice` のステップもありません。

Leanはこれを追跡しています。 `Classical.em` の訴訟によるパースの法則の証明については、

```lean
theorem peirce (A B : Prop) : ((A → B) → A) → A :=
  fun h => (Classical.em A).elim id (fun na => h (fun a => absurd a na))
#print axioms peirce
```

`peirce` は公理 `[propext, Classical.choice, Quot.sound]` に依存するが、@sec:cuho-connectives の直観的な `syl` は何にも依存しないことを出力します。

::: check chk:cuho-classical
1. $((p \to q) \vee r)^{\mathrm{N}}$ を計算します。
2. $\neg\neg\bot \to \bot$ のクローズドタームと $\neg\neg\neg p \to \neg p$ のいずれかを指定してください。
3. `theorem t (p : Prop) : ¬¬(p ∨ ¬p) := fun k => k (Or.inr (fun a => k (Or.inl a)))` は何か公理に依存しますか?
:::
