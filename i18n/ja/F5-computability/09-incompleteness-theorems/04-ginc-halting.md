---
title: 停止問題による不完全性
---

すべての $e \in K$ は真の $\Sigma_1$ 文 $\kappa(\bar{e})$ を与え、$\mathsf{Q}$ がそれを証明します。一貫した理論 $T \supseteq \mathsf{Q}$ と c.e. があれば、公理はすべての $e \notin K$ に対して $\neg \kappa(\bar{e})$ も証明しており、その定理を調べると $K$ が決定されます。 @fig:ginc-halting-to-theory はこの引数を引き出します。それはすぐに不完全性を与えますが、定理が正しい理論に対してのみです。以下のクリーネの証明は一貫性のみを必要とし、第 8 章の分離不可能な集合を使用します。

::: figure fig:ginc-halting-to-theory {fig=f5-ginc-halting-to-theory width=1.0}
$e \in K$ に対する文 $\kappa(\bar{e})$ は $\mathsf{Q}$ の定理です。各 $e \notin K$ について $\neg \kappa(\bar{e})$ も証明された一貫した理論 $T$ は、$K$ を決定します。定理をリストし、$\kappa(\bar{e})$ または $\neg \kappa(\bar{e})$ を待ちます。したがって、$T$ の一部の $\neg \kappa(\bar{e})$ は証明されていません。
:::

## 証人同士の競争

文 $\kappa(\bar{e})$ は真の場合は証明可能ですが、$\mathsf{Q}$ は偽の場合に反駁する必要はありません。 Rosser のデバイスは、これを 2 つの切り離された c.e. で修復します。セット: 一方の証人をもう一方の証人と比較し、小さい方を勝ちにします。

::: proposition prop:ginc-rosser (Rosser's comparison) {lean="none: Mathlib has no proof system for first order logic"}
$A, B \subseteq \mathbb{N}$ を素とします。セット。各 $e \in A$ については $\mathsf{Q} \vdash \alpha(\bar{e})$、各 $e \in B$ については $\mathsf{Q} \vdash \neg \alpha(\bar{e})$ となるような式 $\alpha(x)$ があります。
:::

::: proof
@thm:ginc-ce-sigma-one により、また @thm:ginc-representability の証明のように量化子のブロックを境界付けることにより、$A$ と $B$ は、$\theta_A$ と $\theta_B$ が境界付けされた $\exists w \, \theta_A(x, w)$ と $\exists w \, \theta_B(x, w)$ によって定義されます。させて
$$ \alpha(x) = \exists w \, \bigl( \theta_A(x, w) \wedge \forall z \, (z \preceq w \to \neg \theta_B(x, z)) \bigr) . $$
$e \in A$を証人$n$にしましょう。 $e \notin B$ 以降、各 $\theta_B(\bar{e}, \bar{j})$ は誤りであり、$\mathsf{Q}$ はそれを反論します。 @lem:ginc-order では、証人 $\bar{n}$ によると、$\mathsf{Q} \vdash \alpha(\bar{e})$ になります。 $n$を証人とする$e \in B$とし、$a$を証人とする$\mathsf{Q}$のモデルで$\alpha(\bar{e})$が成り立つとする。 $\bar{n} \preceq a$ の場合は $\neg \theta_B(\bar{e}, \bar{n})$ ですが、$\mathsf{Q}$ は $\theta_B(\bar{e}, \bar{n})$ を証明します。 $a \preceq \bar{n}$ の場合、$a = \bar{j}$ by @lem:ginc-order、$e \notin A$ なので $\theta_A(\bar{e}, \bar{j})$ は false になります。ということで$\mathsf{Q} \vdash \neg \alpha(\bar{e})$。
:::

## クLeanの定理

::: theorem thm:ginc-undecidable (Kleene) {lean="none: Mathlib has no proof system for first order logic"}
$\mathcal{L}_A$ の決定可能な文の集合には、$\mathsf{Q}$ のすべての定理が含まれておらず、$\mathsf{Q}$ が反駁する文も含まれていません。したがって、次のようになります。

1. $\mathcal{L}_A$ における一貫した理論 $T \supseteq \mathsf{Q}$ の定理を決定するプログラムはありません。
2. すべての一貫した理論 $T \supseteq \mathsf{Q}$ と c.e.一連の公理が不完全です。
:::

::: proof
$A = \{ e : \varphi_e(e) = 0 \}$ と $B = \{ e : \varphi_e(e) = 1 \}$ を考えます。これらは互いに素で帰納的に分離できません (@thm:cenum-inseparable)。 @prop:ginc-rosser から $\alpha$ を取得します。決定可能な文のセット $C$ に $\mathsf{Q}$ の定理が含まれており、$\mathsf{Q}$ が反駁する文は含まれていないとします。そうすると$\{ e : \alpha(\bar{e}) \in C \}$が決まります。これには $A$ が含まれていますが、$\mathsf{Q}$ が $e \in B$ に対して $\alpha(\bar{e})$ に反論しているため、$B$ とは切り離されています。これは不可分性と矛盾します。

パート 1 では、$T$ の定理は次のような集合 $C$ を形成します。$\mathsf{Q} \vdash \neg \sigma$ と $T \vdash \sigma$ の場合、$T$ は矛盾します。パート 2 では、c.e. を使用した完全な理論を説明します。公理は決定可能 (@prop:cenum-complete-decidable) であり、パート 1 ではそれを禁止しています。
:::

パート 2 は、Rosser (@cor:inc-rosser) の形式の最初の不完全性定理です。一貫性があれば十分ですが、@thm:inc-first のような $\omega$ 一貫性はありません。前編は@cor:inc-churchの前編です。

証明により、未決定の文が存在することが示され、レースによりそれが 1 つの文に変換されます。 $T$ をパート 2 と同様にして、$\alpha(\bar{e})$ を $\sigma_e$ と書きます。

::: algorithm alg:ginc-rosser (ロッサーのレース)
入力: 数値 $e$。出力: $1$ または $0$、または出力なし。

1. $s = 0, 1, 2, \dots$ の場合: $s$ ステージ (@thm:cenum-theories) の $T$ の定理をリストします。
2. $\sigma_e$ がリストされている場合は、$1$ を出力します。 $\neg \sigma_e$ がリストされている場合は、$0$ を出力します。 $s$ステージで両方が出現した場合は$1$を出力します。
:::

$g$ を @alg:ginc-rosser の部分関数とし、$r$ をそのインデックスとします。 $T \vdash \sigma_r$ の場合、$T$ は $\neg \sigma_r$ を証明しないため、レースは $1$ を出力します。次に、$\varphi_r(r) = 1$、つまり $r \in B$、そして $\mathsf{Q} \vdash \neg \sigma_r$ ですが、これは不可能です。 $T \vdash \neg \sigma_r$の場合は$\varphi_r(r) = 0$、つまり$r \in A$、そして$\mathsf{Q} \vdash \sigma_r$となります。したがって、$T$ はどちらも決定せず、$r \notin A$ 以降、$\mathfrak{N}$ では $\sigma_r$ は false になります。 @fig:ginc-rosserはおもちゃ理論に基づいてレースを進めます。

::: figure fig:ginc-rosser {fig=f5-ginc-rosser width=1.0}
「$\varphi_e(e) = 0$」の証明が出力 $0$ で停止しているおもちゃ理論に関する @alg:ginc-rosser の競争は、出力 $0$ で実行が停止し、その反駁が別の出力で停止しています。 $e = 0$ の場合、ステージ $0$ で証明が勝ちます。 $e = 2$ の場合、$1$ 段階で反駁が勝ちます。プログラムが決して停止しない $e = 22$ の場合、$50$ ステージには何も到着しません。
:::

`examples/F5/arith` の関数 `Race` がアルゴリズムのループです。プルーフ チェックは関数として渡されます。

```go file=examples/F5/arith/search.go region=race
for s := 0; s < limit; s++ {
    if proof(s) {
        return 1, s
    }
    if refute(s) {
        return 0, s
    }
}
return -1, limit
```

## 算術の真実

::: proposition prop:ginc-th-n-not-ce (Truth is not c.e.) {lean="none: the proof needs the representability theorem, which this library has not stated yet"}
$\operatorname{Th}(\mathfrak{N})$ 理論は c.e. ではありません。すべての一貫した理論 $T \supseteq \mathsf{Q}$ と c.e.公理では、真の文 $\neg \kappa(\bar{e})$ が証明されていないままになり、$\Sigma_1$ 文の否定が残ります。
:::

::: proof
$\operatorname{Th}(\mathfrak{N})$ は完全で一貫性があり、$\mathsf{Q}$ が含まれています。 C.E.の場合、@thm:ginc-undecidable のパート 1 に対して、@prop:cenum-complete-decidable によって決定可能になります。 2 番目の主張では、$T$ は @thm:ginc-sigma-one-complete によって $e \in K$ に対する $\kappa(\bar{e})$ を証明します。そのため、$\neg \kappa(\bar{e})$ は証明されません。したがって、$\{ e : T \vdash \neg \kappa(\bar{e}) \}$ は c.e です。 $\overline{K}$ のサブセットであり、$\overline{K}$ は c.e ではありません。 (@prop:cenum-k-ce)。
:::

したがって、真実はC.E.ではありません。タルスキーの定理 (@thm:inc-tarski) は、真実は定義することすらできないということをさらに語っています。この命題は、F2 の @exr:inc-th-not-listable にも答えます。

::: check chk:ginc-halting
1. @thm:ginc-undecidable のパート 2 では、@thm:inc-first のどの仮説がドロップされますか?
2. @alg:ginc-rosser では、$\sigma_e$ と $\neg \sigma_e$ の両方を表示できますか?
3. $e = 22$ のときに $\neg \kappa(\bar{e})$ は真ですか?
:::
