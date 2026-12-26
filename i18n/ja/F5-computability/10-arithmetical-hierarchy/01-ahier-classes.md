---
title: シグマ-n とピ-n の関係
---

A.E. set の形式は $\{ x : \exists y \, R(x, y) \}$ で、決定可能は $R$ です。全体性セットには、Kleene の述語 $T$ (@def:murec-t-predicate) の前に $\forall x \, \exists s$ が必要です。

::: definition def:ahier-sigma-n ($\Sigma_n$ と $\Pi_n$ の関係)
$n \ge 1$ にしましょう。関係 $R \subseteq \mathbb{N}^k$ は、決定可能な関係 $D \subseteq \mathbb{N}^{k + n}$ がある場合、**$\Sigma_n$ 関係**です。
$$ R(x) \iff \exists y_1 \, \forall y_2 \, \exists y_3 \cdots \mathsf{Q} y_n \; D(x, y_1, \dots, y_n) $$
すべての$x \in \mathbb{N}^k$に。ここでは、$n$ 量化子が交互に配置され、$\mathsf{Q}$ は奇数 $n$ の場合は $\exists$、偶数 $n$ の場合は $\forall$ になります。 **$\Pi_n$ リレーション** は、$\forall$ で始まる量化子を持つ同じ形式の 1 つです。 **$\Delta_n$ 関係** は、$\Sigma_n$ と $\Pi_n$ の両方である関係です。あるセット $A \subseteq \mathbb{N}$ が $n$ の $\Sigma_n$ である場合、セット $A \subseteq \mathbb{N}$ は **算術セット** です。
:::

::: lean def:ahier-sigma-n
:::

クラス $\Sigma_n$、$\Pi_n$、および $\Delta_n$ は **算術階層** (@fig:ahier-opening) を形成します。 $\neg$ を量化子を介してプッシュすると、$\Sigma_n$ 関係の補数が $\Pi_n$ であることが示されます。新しい変数の最後または先頭の量化子は、$\Sigma_n \cup \Pi_n \subseteq \Delta_{n + 1}$ を示します。

$\Sigma_1$ セットは c.e. です。セット (@thm:cenum-equivalent-forms) であり、$\Delta_1$ セットが決定可能なセット (@thm:cenum-complement) です。ペアリング機能(@alg:rgm-pair)を介した$\mathbb{N}^k$でも同様です。 $\Sigma_0$ または $\Pi_0$ 関係は、決定可能な関係を意味します。

## 収縮

::: proposition prop:ahier-contraction (収縮)
1. $D$ が決定可能な場合、決定可能な行列を持つ $\exists y \, \exists z \, D(x, y, z) \iff \exists w \, D(x, \pi_1(w), \pi_2(w))$ および $\forall y \, \forall z \, D(x, y, z) \iff \forall w \, D(x, \pi_1(w), \pi_2(w))$。したがって、決定可能な関係の前にある同様の量化子の $n$ 交互ブロックは、最初のブロックが $\exists$ の場合は $\Sigma_n$ 関係を定義し、最初のブロックが $\forall$ の場合は $\Pi_n$ 関係を定義します。
2. リレーションが $\Sigma_n$ となるのは、それが $\mathfrak{N}$ で、無制限の量化子のブロックが $n$ 交互に並ぶ数式、つまり、有界数式 (@def:pa-delta-zero) の前にある最初のブロック $\exists$ を含む数式によって定義されている場合に限ります。最初のブロック $\forall$ を持つ $\Pi_n$ についても同様です。
:::

::: proof
パート 1: $w = \pi(y, z)$ が $\mathbb{N}$ を介して実行されるとき、$(y, z)$ は $\mathbb{N}^2$ を介して実行され、$\pi_1$ と $\pi_2$ は計算可能です。

パート 2、右から左へ: 有界数式は決定可能な関係 (@alg:pa-delta-zero) を定義し、パート 1 は各ブロックをマージします。左から右へ: $R(x) \iff \exists y_1 \cdots \mathsf{Q} y_n \, D(x, y)$ と $D$ を決定可能にします。次に、$D$ と $\neg D$ は c.e. であるため、@thm:ginc-ce-sigma-one によって、制限された $\theta$ と $\theta'$ およびブロック $u = (u_1, \dots, u_m)$ と $v = (v_1, \dots, v_l)$ が存在します。
$$ D(x, y) \iff \mathfrak{N} \models \exists u_1 \cdots \exists u_m \, \theta(x, y, u) \iff \mathfrak{N} \models \forall v_1 \cdots \forall v_l \, \neg \theta'(x, y, v). $$
$\mathsf{Q}$ が $\exists$ の場合、$D$ の代わりに $\theta$ を含む $\exists u$ ブロックを配置します。 $\mathsf{Q}$ が $\forall$ の場合、$\forall v$ ブロックを $\neg \theta'$ に置きます。新しいブロックは最後のブロックに結合し、式には $n$ ブロックが含まれます。 $\Pi_n$ の場合も証明は同じです。
:::

::: lean prop:ahier-contraction
:::

数式内で、有界数式 $z + z = (x + y) \cdot S(x + y) + (y + y)$ は $z = \pi(x, y)$ と言い、ブロック (@fig:ahier-prefixes) を縮小します。

::: algorithm alg:ahier-classify (プレネックス式のレベル)
入力: $\mathcal{L}_A$ の式 $\varphi$。出力: そのレベル、または「形式ではない」。

1. 残りが制限されるまで、制限されていない量化子を先頭から取り除きます。接続詞が最初に来る場合は、「その形式ではない」と出力します。
2. 何も削除されなかった場合は、$\Delta_0$ を出力します。それ以外の場合は、$n$ のようにブロックをカウントし、最初のブロックが $\exists$ の場合は $\Sigma_n$ を出力し、$\forall$ の場合は $\Pi_n$ を出力します。
:::

```go file=examples/F5/hier/classify.go region=classify
qs, _, err := Prefix(f)
if err != nil || len(qs) == 0 {
    return Level{}, err
}
l := Level{Sigma: qs[0].Kind == fol.Ex, N: 1}
for i := 1; i < len(qs); i++ {
    if qs[i].Kind != qs[i-1].Kind {
        l.N++ // a new block starts here
    }
}
return l, nil
```

レベルは上限にすぎません。`Classify` は、$\mathbb{N}$ を定義する $\forall y \, \exists z \, (y < z \wedge x = x)$ を $\Pi_2$ に配置します。

::: figure fig:ahier-prefixes {fig=f5-ahier-prefixes width=1.0}
同様の量化子の各ブロックは 1 つのボックスです。プレフィックス $\exists \exists \forall \forall \exists$ には $3$ ブロックがあり、$\Sigma_3$ になります。
:::

## 閉鎖

::: theorem thm:ahier-closure (閉鎖)
$n \ge 1$ にしましょう。

1. $R \subseteq \mathbb{N}^j$ が $\Sigma_n$ で、$f \colon \mathbb{N}^k \to \mathbb{N}^j$ が合計計算可能である場合、$\{ x : R(f(x)) \}$ は $\Sigma_n$ になります。したがって、$A \le_m B \in \Sigma_n$ は $A \in \Sigma_n$ を意味します。
2. $\Sigma_n$ は、$\wedge$、$\vee$、$\exists y$、および有界数量子 $\forall y < z$ および $\exists y < z$ の下で閉じられます。
3. $\Pi_n$ は、$\wedge$、$\vee$、$\forall y$ および有界数量子の下で閉じられ、$\Delta_n$ は $\wedge$、$\vee$、$\neg$ および有界数量子の下で閉じられます。
:::

::: proof
パート 1: $D(f(x), y)$ は決定可能です。

パート 2、$\wedge$ および $\vee$ の場合: 個別のバインド変数がある場合、$(\exists y_1 \forall y_2 \cdots D) \wedge (\exists u_1 \forall u_2 \cdots D')$ は $\exists y_1 \, \exists u_1 \, \forall y_2 \, \forall u_2 \cdots (D \wedge D')$ と同等であり、@prop:ahier-contraction はペアをマージします。前の$\exists y$が最初のブロックに参加します。

有界量化子については、$n \ge 0$ の帰納法により、$\Sigma_n$ と $\Pi_n$ が $\forall y < z$ と $\exists y < z$ の下で閉じられることを証明します。 $n = 0$ の場合、プログラムは $z$ のケースをチェックします。 $n \ge 1$にしましょう。 $\Sigma_n$ 関係は、$\Pi_{n - 1}$ 内の $P$ を含む $\exists v \, P$ の形式になります。それから
$$ \forall y < z \, \exists v \, P(x, y, v) \iff \exists s \, \forall y < z \, P(x, y, \operatorname{entry}(s, y + 1)). $$
左から右に、証人 $v_0, \dots, v_{z - 1}$ を 1 つのシーケンス $s$ (@thm:rgm-sequence-coding) としてコーディングします。関係 $P(x, y, \operatorname{entry}(s, y + 1))$ は、パート 1 によって $\Pi_{n - 1}$ であり、($n = 1$ の場合は直接) 補完されます。また、帰納法仮説によるその $\forall y < z$ も同様です。また、$\exists y < z \, \exists v \, P \iff \exists v \, \exists y < z \, P$。これは、$\Pi_{n - 1}$ の帰納仮説による $\Sigma_n$ です。 $\Pi_n$の場合は補足によりデュアルとなります。

パート 3 はパート 2 から補足して続きます。
:::

::: lean thm:ahier-closure
:::

::: check chk:ahier-classes
1. @alg:ahier-classify は $\forall x \, \forall y \, \exists z \, \exists w \, (x + y < z \cdot w)$ にどのレベルを与えますか?
2. $\{ e : W_e \ne \emptyset \}$ は $\Sigma_1$ セットですか?数量詞を書きます。
3. @thm:ahier-closure の証明に $\forall y < z \, \exists v$ のシーケンス $s$ が必要なのはなぜですか?
:::
