---
title: シークエント
---

自然演繹では、消去法は上記とは別の式を使用します。ルール ${\wedge}\mathrm{E}$ は、大きい可能性のある $A \wedge B$ の導出から $A$ を導き出します。ゲンツェンは、あらゆるルールが式を構築する微積分を望んでいました。彼は導入部を維持し、消去法を仮定に接続詞を導入するルールに変えました。したがって、導出の行にはその前提をリストする必要があり、そのような行は連続したものになります。

## シークエントとLJのルール

式は第 3 章のものです。原子 $p$、$q$、$r$、...、式 $\bot$、$A \wedge B$、$A \vee B$、$A \to B$ ($\neg A$ は $A \to \bot$ の略です)。

::: definition def:cutel-sequent (続いて)
**連続**は、数式の有限多重集合 $\Gamma$ の *左側* と数式 $C$ の *右側* のペア $\Gamma \Rightarrow C$ です。 「$\Gamma$の公式は$C$を与える」と読みます。 $A$ のもう 1 つのコピーを持つ $\Gamma$ には $\Gamma, A$、コピーが追加された 2 つのマルチセットの結合には $\Gamma, \Delta$、左側が空のシーケンスには $\Rightarrow C$ と書きます。
:::

::: lean def:cutel-sequent
:::

マルチセットは、要素が複数回出現できるセットです。$p, q, p$ の順序はカウントされませんが、$p$ の 2 つのコピーはカウントされます。したがって、$p, q, p \Rightarrow r$ と $q, p, p \Rightarrow r$ は同じシーケンスであり、$p, q \Rightarrow r$ は別のシーケンスです。

::: definition def:cutel-lj (微積分LJ)
**逐次計算** LJ のルールは次のとおりです。ここで、$p$ は原子、$\Gamma$ は任意のマルチセット、$A$、$B$、$C$ は任意の式です。
$$ \dfrac{}{\Gamma, p \Rightarrow p}\ \mathrm{Ax} \qquad \dfrac{}{\Gamma, \bot \Rightarrow C}\ \mathrm{L}{\bot} $$
$$ \dfrac{\Gamma \Rightarrow A \quad \Gamma \Rightarrow B}{\Gamma \Rightarrow A \wedge B}\ \mathrm{R}{\wedge} \qquad \dfrac{\Gamma, A, B \Rightarrow C}{\Gamma, A \wedge B \Rightarrow C}\ \mathrm{L}{\wedge} $$
$$ \dfrac{\Gamma \Rightarrow A}{\Gamma \Rightarrow A \vee B}\ \mathrm{R}{\vee}_1 \qquad \dfrac{\Gamma \Rightarrow B}{\Gamma \Rightarrow A \vee B}\ \mathrm{R}{\vee}_2 \qquad \dfrac{\Gamma, A \Rightarrow C \quad \Gamma, B \Rightarrow C}{\Gamma, A \vee B \Rightarrow C}\ \mathrm{L}{\vee} $$
$$ \dfrac{\Gamma, A \Rightarrow B}{\Gamma \Rightarrow A \to B}\ \mathrm{R}{\to} \qquad \dfrac{\Gamma, A \to B \Rightarrow A \quad \Gamma, B \Rightarrow C}{\Gamma, A \to B \Rightarrow C}\ \mathrm{L}{\to} $$
線の上のシーケンスは *前提* であり、その下のシーケンスは *結論* です。左のルールでは、結論の公式 $A \wedge B$、$A \vee B$、または $A \to B$ が *主公式* であり、ルールはそれに *作用します。正しいルールでは、結論の右側が主要です。マルチセット $\Gamma$ は *コンテキスト* です。 *導出* は、各シーケンスとそのすぐ上のシーケンスがルールのインスタンスであるシーケンスの有限ツリーです。これは、ルートのシークエントである *end sequent* の派生です。派生がある場合、シークエントは *LJ で派生可能*です。
:::

::: lean def:cutel-lj
:::

右側のルールは自然演繹の導入であり、左側に前提条件が書かれています。左側のルールは消去の作業を行います。ルール $\mathrm{L}{\wedge}$ は、$A$ および $B$ から続くものはすべて $A \wedge B$ から続くことを示し、$\mathrm{L}{\to}$ は、$\Gamma$ が $A$ を与える場合、$A \to B$ は $B$ で置き換えられる可能性があることを示します。 $\mathrm{L}{\to}$ の左側の前提は $A \to B$ を維持し、他の前提はその主公式を維持しません。 @sec:cutel-g4ip は、これが検索に重要​​である理由を示しています。

Gentzen 自身の LJ にも、左側に数式を追加したり、その 2 番目のコピーを削除したり、数式 [@gentzen1935] の順序を変更したりするルールがありました。 $\Gamma$ はマルチセットであり、@sec:cutel-structural は他の 2 つがルールなしで実行できることを示しているため、ここでは順序がなくなりました。この形式の微積分は、クLeanの微積分 G3 [@kleene1952] に遡り、[@troelstra2000] では G3ip と呼ばれます。私たちはそれをLJという名前のままにします。

$p \wedge q \Rightarrow q \wedge p$ の派生は次のとおりです。
$$ \dfrac{\dfrac{\dfrac{}{p, q \Rightarrow q}\ \mathrm{Ax} \qquad \dfrac{}{p, q \Rightarrow p}\ \mathrm{Ax}}{p, q \Rightarrow q \wedge p}\ \mathrm{R}{\wedge}}{p \wedge q \Rightarrow q \wedge p}\ \mathrm{L}{\wedge} $$
下から読むと検索になります。後続の $p \wedge q \Rightarrow q \wedge p$ は、$p \wedge q$ 上の $\mathrm{L}{\wedge}$ または $\mathrm{R}{\wedge}$ でのみ終了でき、どちらのルールでもどの前提を探すかが決まります。 LJ ルールの前提にあるすべての式は、その結論の式の部分式であるため、検索では式を推測する必要はありません。 @sec:cutel-consequences はこの結果を描きます。

::: definition def:cutel-height (高さとサイズ)
派生の *高さ* はその最長の分岐上のルールの数であり、その *サイズ* はそのルールの数です。公理 $\mathrm{Ax}$ または $\mathrm{L}{\bot}$ 自体は、高さ $1$ とサイズ $1$ を持ちます。
:::

::: lean def:cutel-height
:::

上記の導出の高さは $3$、サイズは $4$ です。この章の証明は高さに関する帰納法によって行われます。ルールの前提は結論よりも導出の高さが低いため、これは F2 (@lem:pnd-induction-derivations) の導出に関する別の形式の帰納法です。

公理にはアトムが必要ですが、複合 $A$ を含む $\Gamma, A \Rightarrow A$ は依然として導出可能です。導出では、$A$ を両側で分解します。

::: lemma lem:cutel-identity (アイデンティティ)
すべてのマルチセット $\Gamma$ および式 $A$ について、後続の $\Gamma, A \Rightarrow A$ は LJ で導出可能です。
:::

::: proof
$A$ の誘導。 $A$ が原子の場合は $\mathrm{Ax}$ を使用し、$A = \bot$ の場合は $\mathrm{L}{\bot}$ を使用します。 $A = B \wedge C$ の場合、帰納法仮説により $\Gamma, C, B \Rightarrow B$ および $\Gamma, B, C \Rightarrow C$ が得られます。 $\mathrm{R}{\wedge}$ は $\Gamma, B, C \Rightarrow B \wedge C$ を与え、$\mathrm{L}{\wedge}$ は $\Gamma, B \wedge C \Rightarrow B \wedge C$ を与えます。 $A = B \vee C$ の場合、仮説は $\Gamma, B \Rightarrow B$ と $\Gamma, C \Rightarrow C$ を与え、$\mathrm{R}{\vee}_1$、$\mathrm{R}{\vee}_2$、そして $\mathrm{L}{\vee}$ は $\Gamma, B \vee C \Rightarrow B \vee C$ を与えます。 $A = B \to C$ の場合、仮説は $\Gamma, B \to C, B \Rightarrow B$ と $\Gamma, B, C \Rightarrow C$ を与え、これらは $\mathrm{L}{\to}$ の前提となり、結論は $\Gamma, B \to C, B \Rightarrow C$ となり、$\mathrm{R}{\to}$ は $\Gamma, B \to C \Rightarrow B \to C$ を与えます。
:::

::: lean lem:cutel-identity
:::

パッケージの関数 `Id` は、この派生を構築します。

## 導出のチェッカー

パッケージ `examples/F7/seq` は、`examples/F7/cuho` の式を使用します。 `Sequent` には、マルチセットとして扱われるスライス `Gamma` と式 `C` があります。 `Deriv` には、その終了シーケンス、最後のルールの名前、主公式 (@sec:cutel-structural のカットのカット公式)、およびその前提の導出があります。

::: algorithm alg:cutel-lj (Check a derivation in LJ) {lean="none: Lean checks derivations by their types, so a checker for raw derivation trees is not written"}
入力: 導出 $d$。出力: $d$ のすべてのステップが LJ のルールのインスタンスである場合は何も表示されません。そうでない場合は、理由付きでステップが表示されます。ルールの前提条件はルールの前にチェックされるため、報告されるステップにはその上に正しいステップが含まれます。

1. $d$ の前提の導出を確認します。いずれかが失敗した場合は、その失敗を返します。
2. $d$ の最後のルールに正しい数の敷地があることを確認してください。
3. $\mathrm{Ax}$ の場合は右側が左側の原子であること、$\mathrm{L}{\bot}$ の場合は左側に $\bot$ があることを確認します。右側のルールの場合、右側に接続詞があること、および各前提がルールが要求するシーケンスであることを確認し、左側をマルチセットとして比較します。左側のルールの場合は、主公式がルールの接続詞とともに左側にあることを確認し、そのコピーを 1 つ削除し、同じ方法で前提を比較します。
:::

関数 `Check` は、前提条件の後の各ステップに `checkStep` を適用します。以下は左ルールとカットの場合です。これらの中で、`left` は主公式をチェックして左側から削除し、`prem` は前提と順序を比較し、`bad` はエラーを返します。

```go file=examples/F7/seq/seq.go region=cutel-check
case LAnd:
    rest, ok := left(cuho.And)
    if !ok || !prem(0, with(rest, d.Main.A, d.Main.B), c) {
        return bad("the premise is not Γ, A, B ⇒ C")
    }
case LOr:
    rest, ok := left(cuho.Or)
    if !ok || !prem(0, with(rest, d.Main.A), c) || !prem(1, with(rest, d.Main.B), c) {
        return bad("the premises are not Γ, A ⇒ C and Γ, B ⇒ C")
    }
case LImp:
    rest, ok := left(cuho.Imp)
    if !ok || !prem(0, g, d.Main.A) || !prem(1, with(rest, d.Main.B), c) {
        return bad("the premises are not Γ, A → B ⇒ A and Γ, B ⇒ C")
    }
case Cut:
    if d.Main == nil || !prem(0, g, d.Main) || !prem(1, with(g, d.Main), c) {
        return bad("the premises are not Γ ⇒ D and Γ, D ⇒ C")
    }
```

関数 `Show` は、ルールの前提をその下にインデントして、末尾からの派生を 1 行に 1 つのルールで出力します。パッケージのサンプル `ExampleCheck` は、上記の導出を構築してチェックし、正しい公理を $q \Rightarrow p$ を要求するステップで置き換えます。

```text
L∧   p ∧ q ⇒ q ∧ p
  R∧   p, q ⇒ q ∧ p
    Ax   p, q ⇒ q
    Ax   p, q ⇒ p
<nil>
Ax at q ⇒ p: the right side is not an atom of the left side
```

最初のチェックではエラーは返されず、Go は `<nil>` として出力します。 2 つ目は、チェッカーが最初に前提条件をテストするため、先頭で失敗します。

::: check chk:cutel-sequents
1. LJ で $\Rightarrow p \to (q \to p)$ を導出してください。
2. LJ のどのルールで $p \vee q \Rightarrow q \vee p$ の派生を終了できますか?どれが派生につながりますか?
3. $p, p \Rightarrow q \wedge p$ は $p \Rightarrow q \wedge p$ と同じシーケンスですか?どちらかが派生可能ですか?
:::
