---
title: コファイナリティ
---

順序数 $\alpha$ の一部のサブセットは $\alpha$ の先頭に達し、他のサブセットはその下で停止します。 $\alpha$ の共終性は、最上位に到達するサブセットの最低次タイプです。

::: definition def:cof-cofinal (コファイナルサブセット)
$\alpha$ を順序数とします。各 $\beta < \alpha$ に $\beta \le \gamma$ を含む $\gamma \in X$ がある場合、サブセット $X \subseteq \alpha$ は、$\alpha$ の **共同最終サブセット**です。 $\alpha$ の値を持つ関数は、その範囲が $\alpha$ の cofinal サブセットである場合、$\alpha$ で cofinal になります。
:::

::: lean def:cof-cofinal
:::

したがって、$\alpha$ の要素がすべての $X$ の上にない場合、$X$ は $\alpha$ の共同最終になります。空のセットは $0$ の最終です。 $\alpha = \beta + 1$ の場合、$\alpha$ のサブセットは、$\beta$ が含まれる場合に正確に cofinal になります。 $\alpha$ が制限の場合、サブセット $X$ は $\sup X = \alpha$ のときとまったく同じ最終になります。

::: definition def:cof-cofinality (コファイナリティ)
順序数 $\alpha$ の **cofinality** ($\operatorname{cf} \alpha$ と書きます) は、$\alpha$ の cofinal サブセットの最小次数タイプです。
:::

::: lean def:cof-cofinality
:::

順序数 $\alpha$ はそれ自体の cofinal サブセットであるため、$\operatorname{cf} \alpha \le \alpha$ になります。 $X$ が $\operatorname{cf} \alpha$ 型の cofinal サブセットである場合、$X$ を昇順に列挙すると、$\operatorname{cf} \alpha$ から $\alpha$ まで厳密に増加する cofinal マップになります。

::: example ex:cof-small (小規模な共終点)
1. $\operatorname{cf} 0 = 0$。$\emptyset$ は $0$ の共同最終であるため。
2. $\operatorname{cf} (\beta + 1) = 1$。$\{\beta\}$ は cofinal であり、$\beta + 1$ の cofinal サブセットは空ではないためです。
3. $\operatorname{cf} \omega = \omega$。 $\omega$ の有限で空でないサブセットには最大の要素 $n$ があり、$n + 1$ はその上にあります。したがって、$\omega$ の各 cofinal サブセットは無限で、その順序タイプは $\omega$ です。
4. $\operatorname{cf} (\omega + \omega) = \omega$。パート 3 と同様、集合 $\{\omega + n : n < \omega\}$ は共同最終であり、有限集合は共同最終ではありません。
5. $\operatorname{cf} \omega_\omega = \omega$。 $\omega_\omega$ は $\omega_n$ の最高値であるため、セット $\{\omega_n : n < \omega\}$ は $\omega_\omega$ の共同最終です。
:::

@fig:cof-cofinal はパート 4 を示しています。順序数 $\omega + \omega$ には多くの cofinal サブセットがあり、それぞれの順序タイプは $\omega$ 以上です。

::: figure fig:cof-cofinal {fig=f3-cof-cofinal width=0.85}
順序数の $\omega + \omega$。カラーのポイント $\omega + 2n$ は、注文タイプ $\omega$ の共同サブセットを形成します。最初のブロック $\omega$ は、$\omega$ がすべての上にあるため、最終ブロックではありません。
:::

cofinal マップは増加する必要はありません。次の補題は、任意の余終マップを、それより大きな型の余終サブセットに変換します。

::: lemma lem:cof-any-map (cofinal マップは cofinal サブセットを提供します)
$\beta$ と $\alpha$ を順序数とします。関数 $h : \beta \to \alpha$ が $\alpha$ で cofinal である場合、$\operatorname{cf} \alpha \le \beta$ になります。
:::

::: proof
各 $\eta < \xi$ の $h(\eta) < h(\xi)$ の場合は $\xi < \beta$ をレコードと呼び、$R$ をレコードのセットとします。マップ $h$ は $R$ 上で厳密に増加しています。したがって、$h[R]$ の注文タイプは $R$ であり、$R \subseteq \beta$ 以降、最大でも $\beta$ になります。

$h[R]$ が $\alpha$ の cofinal であることを示します。 $\gamma < \alpha$にしましょう。 $h$ は cofinal であるため、一部の $\xi$ には $h(\xi) \ge \gamma$ があります。少なくともそのような$\xi$を考えてください。各 $\eta < \xi$ には $h(\eta) < \gamma \le h(\xi)$ があるため、$\xi$ はレコードであり、$h(\xi) \in h[R]$ は $\gamma$ 以上になります。したがって、$\operatorname{cf} \alpha$ はせいぜい $h[R]$ のタイプであり、せいぜい $\beta$ です。
:::

::: lean lem:cof-any-map
:::

::: proposition prop:cof-cof-cof (共同ファイナリティは枢機卿です)
$\alpha$ を順序数とします。

1. $\operatorname{cf} \alpha$ is a cardinal.
2. $\operatorname{cf} \operatorname{cf} \alpha = \operatorname{cf} \alpha$。
3. $\alpha$ が制限の場合は、$\operatorname{cf} \alpha \ge \omega$ になります。
:::

::: proof
1. $\theta = \operatorname{cf} \alpha$ と $f : \theta \to \alpha$ を厳密に増加させて一致させます。 $g : |\theta| \to \theta$ を全単射とする。マップ $f \circ g$ は $f$ と同じ範囲を持っているため、$\alpha$ で最終的に一致し、@lem:cof-any-map は $\theta \le |\theta|$ になります。つまり、$\theta = |\theta|$、そして$\theta$は枢機卿です。
2. @exr:cof-cof-cofです。
3. 極限 $\alpha$ の有限で空ではないサブセットには最大の要素 $\gamma$ があり、$\gamma + 1 < \alpha$ はその上にあります。したがって、$\alpha$ の cofinal サブセットは無限です。
:::

::: lean prop:cof-cof-cof
:::

基数 $\kappa$ の場合、順序数、第 6 章の最初の順序数として $\kappa$ の共同終端性として $\operatorname{cf} \kappa$ と書きます。パート 1 では、$\operatorname{cf} \kappa$ が基数で、$\operatorname{cf} \kappa \le \kappa$ となります。

## イプシロン ゼロより下の順序数

各順序数 $\alpha < \varepsilon_0$ は正規形 (@thm:oar-cantor-normal-form) を持ち、正規形の最後の項は共終性を与えます。ゼロ以外の $\alpha$ を $\alpha = \beta + \omega^\gamma$ として書き込みます。ここで、$\omega^\gamma$ は最後の項の 1 つのコピーです。 $\gamma = 0$の場合は$\alpha = \beta + 1$が後継となり、$\operatorname{cf} \alpha = 1$となります。 $\gamma > 0$ の場合、$\alpha$ が制限となり、これらの項 $\alpha[n]$ が共終シーケンスを形成します。

$$\alpha[n] = \beta + \omega^\delta \cdot n \text{ if } \gamma = \delta + 1, \qquad \alpha[n] = \beta + \omega^{\gamma[n]} \text{ if } \gamma \text{ is a limit}.$$

$\gamma = \delta + 1$ の場合、順序数 $\omega^{\delta + 1} = \omega^\delta \cdot \omega$ は $\omega^\delta \cdot n$ の上限です。極限 $\gamma$ の場合、順序数 $\omega^\gamma$ は $\omega^\xi$ と $\xi < \gamma$ (@def:oar-exponentiation) の上限であり、$\gamma$ での帰納法により、$\gamma[n]$ は $\gamma$ の共同最終となります。加算は右側の引数で連続するため、どちらの場合も $\alpha[n]$ は $\alpha$ で共終になります。したがって、各制限 $\alpha < \varepsilon_0$ に対して $\operatorname{cf} \alpha = \omega$ になります。

::: algorithm alg:cof-ordinal (イプシロン ゼロ未満のコファイナリティ)
入力: 通常形式の順序数 $\alpha < \varepsilon_0$。出力: $\operatorname{cf} \alpha$、および極限 $\alpha$ の場合は共終シーケンスの項 $\alpha[n]$。

1. $\alpha = 0$ の場合は、$0$ を返します。 $\alpha$ の最後の指数が $0$ の場合、$1$ を返します。
2. それ以外の場合は、$\omega$ を返します。上記の 2 つのルールに従って $\alpha[n]$ を計算し、$\gamma$ が制限である場合、それらを再度 $\gamma$ に適用します。
:::

Go コードは、標準形式に第 5 章のパッケージ `cnf` を使用します。

```go file=examples/F3/cof/cof.go region=cof
// Cof returns the cofinality of a below ε₀: 0 for 0, 1 for a successor and ω for a limit.
func Cof(a cnf.Ord) cnf.Ord {
    switch {
    case a.IsZero():
        return cnf.Nat(0)
    case a.IsSucc():
        return cnf.Nat(1)
    default:
        return cnf.Omega()
    }
}

// Seq returns term n of a cofinal sequence of the limit a. Write a = β + ω^γ. Then term n is β + ω^δ·n when
// γ = δ + 1, and β + ω^(γ[n]) when γ is a limit, where γ[n] is term n of the sequence of γ.
func Seq(a cnf.Ord, n uint64) cnf.Ord {
    last := a[len(a)-1]
    beta := append(cnf.Ord{}, a[:len(a)-1]...)
    if last.Coef > 1 {
        beta = append(beta, cnf.Term{Exp: last.Exp, Coef: last.Coef - 1})
    }
    g := last.Exp
    if g.IsSucc() {
        if n == 0 {
            return beta
        }
        return cnf.Add(beta, cnf.Ord{{Exp: pred(g), Coef: n}})
    }
    return cnf.Add(beta, cnf.OmegaPow(Seq(g, n)))
}

// pred returns δ for a successor γ = δ + 1.
func pred(g cnf.Ord) cnf.Ord {
    d := append(cnf.Ord{}, g[:len(g)-1]...)
    if c := g[len(g)-1].Coef; c > 1 {
        d = append(d, cnf.Term{Coef: c - 1})
    }
    return d
}
```

たとえば、$\alpha = \omega^2 \cdot 3$ には $\beta = \omega^2 \cdot 2$ と $\gamma = 2$ があるため、$\alpha[n] = \omega^2 \cdot 2 + \omega \cdot n$ になります。 $\alpha = \omega^\omega$、$\alpha[n] = \omega^n$用。テストでは、第 5 章の正規形の共終性をチェックします。3000 個のランダム正規形について、項 $\alpha[n]$ が $\alpha$ の下にあり、増加し、それぞれの小さなランダム順序数を通過することを確認します。

::: check chk:cof-cofinality
1. $\operatorname{cf} (\omega \cdot 3 + 2)$、$\operatorname{cf} \omega^2$、$\operatorname{cf} (\omega^\omega + \omega^2)$ を見つけます。
2. $\omega + 1$ のどのサブセットが最終的ですか?
3. $\omega$では偶数のセットが最終ですか？素数の集合ですか？
:::
