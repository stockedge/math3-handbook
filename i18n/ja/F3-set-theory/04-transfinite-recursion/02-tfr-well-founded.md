---
title: 十分な根拠のある関係
---

超限帰納法の証明では、最小の反例を探します。最小要素には線形順序が必要ですが、証明には反例のみが必要で、その下に反例はありません。これは最小限の要素であり、どのような関係においても意味があります。

## 定義

$R$ を集合 $A$、つまり $R \subseteq A \times A$ 上の関係とし、$(y, x) \in R$ を $y \mathrel{R} x$ と書きます。 $x \in A$ の *前身* は、$y \in A$ と $y \mathrel{R} x$ であり、これらのセットを $\operatorname{pred}_R(x)$ と書きます。 $y \in X$ が $y \mathrel{R} m$ を持たない場合、集合 $X \subseteq A$ の要素 $m$ は、$X$ の *$R$-minimal* になります。

::: definition def:tfr-well-founded (十分な根拠のある関係)
$A$ の空ではないサブセット $X$ に $R$ 最小要素がある場合、集合 $A$ 上の関係 $R$ は **十分に根拠があります**。
:::

::: lean def:tfr-well-founded
:::

最小限の要素が最小限であるため、適切な順序は十分に根拠があります。しかし、十分に根拠のある関係は命令である必要はありません。推移的である必要はなく、2 つの点が比較できる必要もありません。

::: example ex:tfr-wf-examples (十分な根拠があるかどうか)
1. $\omega$ 上の関係 $<$ には十分な根拠があり、それぞれの順序も適切です。
2. $\mathbb{Z}$ 上の関係 $<$ には十分な根拠がありません。$\mathbb{Z}$ には最小限の要素がありません。
3. 正の整数では、$y$ が $x$ と $y \ne x$ を割ったとき、$y \mathrel{R} x$ とします。この関係には十分な根拠があります。空ではないセット $X$ では、通常の順序での最小数は $R$-minimal です。 $2$ と $3$ は比較できないため、これは線形ではありません。
4. $\mathcal{P}(\omega)$ に適切に含めることには十分な根拠がありません。セット $X_n = \{k \in \omega : k \ge n\}$ は、$X_{n+1} \subsetneq X_n$ のように、最小要素のないセットを形成します。
5. ループ $x \mathrel{R} x$ との関係は十分に根拠がありません。集合 $\{x\}$ には最小要素がありません。サイクル $x_0 \mathrel{R} x_1 \mathrel{R} \dots \mathrel{R} x_k \mathrel{R} x_0$ との関係もありません。
:::

$R$ が十分に根拠がある場合、各 $n$ に対して $x_{n+1} \mathrel{R} x_n$ を伴う $A$ 内に $x_0, x_1, x_2, \dots$ というシーケンスは存在しません。つまり、その項のセットには最小要素がありません。このようなシーケンスは無限降順シーケンスです。逆も成り立ちますが、その証明により、無限に多くの選択が次々と行われます。第 7 章では、この原則を依存選択の公理と名付け、@exr:tfr-descending がそれを使用します。

## 十分に根拠のある関係に基づく誘導

::: proposition prop:tfr-well-founded-induction (十分に根拠のある帰納法)
$R$ を集合 $A$ 上の十分に根拠のある関係とし、$X \subseteq A$ とします。各 $x \in A$ について、$\operatorname{pred}_R(x) \subseteq X$ の場合は $x \in X$ であるとします。続いて$X = A$。
:::

::: lean prop:tfr-well-founded-induction
:::

この証明は、@thm:tfr-induction のパート 1 の証明であり、最小要素の代わりに最小要素が含まれています。 @exr:tfr-wf-induction-proof で書き出します。それぞれの適切な順序は十分に根拠のある関係であり、適切な順序の $\operatorname{pred}_<(a) = W_a$ の場合、命題には @thm:tfr-induction のパート 1 が含まれます。

## メンバーシップには十分な根拠がある

基礎の公理 (@def:zfc-foundation) は、空ではない各集合 $x$ には、$y \cap x = \emptyset$ を持つ要素 $y$ があると述べています。このような $y$ は、$x$ の $\in$ 最小要素です。したがって、財団は、$\in$ が各セットで十分に根拠があると言っています。公理は集合について語っています。次の命題はクラスについても同じことを与えます。

::: proposition prop:tfr-epsilon-well-founded (メンバーシップには十分な根拠がある)
1. 各セット $A$ について、$A$ 上の関係 $\in$ は十分に根拠があります。
2. 空ではない各クラス $C$ には、$\in$ 最小要素 ($m \cap C = \emptyset$ を含む一部の $m \in C$) があります。
:::

::: proof
1. $X \subseteq A$ を空にしないようにします。財団は $m \cap X = \emptyset$ とともに $m \in X$ を与え、この $m$ は $X$ における $\in$ 最小です。
2. $x \in C$ を取得してください。 $x \cap C = \emptyset$ の場合、$x$ は $\in$ 最小になります。そうでない場合は、サブセットとして $x$ を含む推移的なセットが必要です。 $\omega$ (@thm:zrel-recursion) の再帰定理により、$T_0 = x$ と $T_{n+1} = \bigcup T_n$ の数列が存在します。差し替え合体で$T = \bigcup_{n \in \omega} T_n$がセットになります。これは推移的です。$u \in v \in T_n$ の場合は $u \in T_{n+1}$ です。これで、$T \cap C$ は分離によるセットになり、$x \cap C$ が含まれるため空ではなくなります。財団は $m \in T \cap C$ に $m \cap (T \cap C) = \emptyset$ を与えます。 $T$ は推移的であるため、$m$ の各要素は $T$ 内にあります。つまり$m \cap C = \emptyset$。
:::

::: lean prop:tfr-epsilon-well-founded
:::

証明内の集合 $T$ は、$x$ をサブセットとして含む最小推移集合である $x$ の推移閉包です。第 10 章ではそれを研究し、宇宙全体にわたる $\in$ の帰納と再帰を証明します。この章については、パート 1 だけで十分です。

## 有限関係のランク

$R$ を有限集合 $A$ 上の十分に根拠のある関係とする。 $x \in A$ の *ランク* は番号です
$$ \operatorname{rk}_R(x) = \max \{\operatorname{rk}_R(y) + 1 : y \mathrel{R} x\} , $$
$x$ に先行者がない場合は、$\operatorname{rk}_R(x) = 0$ を使用します。この定義では、先行者のランクを使用して $x$ のランクを指定するため、$R$ の再帰になります。セクション 4.3 は、このような再帰には解が 1 つだけあることを示しています。 @fig:tfr-well-founded はランクとの関係を描きます。

::: figure fig:tfr-well-founded {fig=f3-tfr-well-founded width=0.6}
$y \mathrel{R} x$ の場合、$y$ から $x$ への矢印を含む、6 つのポイントに関する十分に根拠のある関係。各ポイントはそのランクの最上位に位置します。ポイント $a$ および $b$ には先行ポイントがありません。ポイント $f$ のランクは $3$ で、そこからの最長の下降チェーン (色付き) は $f, e, c, a$ です。
:::

$R$ の帰納法により、$x$ のランクは、各 $i$ の $x_{i+1} \mathrel{R} x_i$ を持つ最長チェーン $x = x_0, x_1, \dots, x_k$ の長さになります。 $x$ からのこのようなチェーンは、前の $y$ に進み、その後 $y$ からのチェーンとして継続するため、その最大長は $\max\{\text{length from } y + 1\}$ となり、同じ再帰になります。有限関係は、循環がない場合 (@exr:tfr-which-well-founded) に正確に根拠があります。以下のプログラムは再帰に従います。 $x$ の前に $x$ の前任者を訪問し、まだ終了していない点に戻ったときにサイクルを見つけます。

::: algorithm alg:tfr-rank (有限関係のランク)
1. すべてのポイントを未訪問としてマークする
2. $x$ にアクセスするには: $x$ が終了したら停止します。 $x$ が進行中の場合は、サイクルを報告します
3. $x$ を進行中としてマークし、$r(x) = 0$ を設定します
4. $x$ の各先行 $y$: $y$ にアクセスし、$r(x) = \max(r(x), r(y) + 1)$ を設定します。
5. マーク $x$ が終了しました
6. 各ポイントを訪れて$r$を返す
:::

```go file=examples/F3/wf/wf.go region=rank
visit = func(x int) error {
    switch state[x] {
    case done:
        return nil
    case busy: // x is below itself: a cycle
        return ErrNotWellFounded
    }
    state[x] = busy
    rank[x] = 0 // the supremum of the empty set
    for _, y := range r.Pred[x] {
        if err := visit(y); err != nil { // first the values below x
            return err
        }
        if rank[y]+1 > rank[x] {
            rank[x] = rank[y] + 1 // rank(x) = sup{rank(y) + 1 : y R x}
        }
    }
    state[x] = done
    return nil
}
```

テストでは、サイクルのない 300 のランダムな関係について、すべてのチェーンを試して見つかった最長のチェーンとランクを比較します。また、ループまたはサイクルとの関係によりプログラムがエラーを報告するかどうかもチェックされます。

::: check chk:tfr-well-founded
1. $\omega$ 上の $y \mathrel{R} x \iff y = x + 1$ の関係には十分な根拠がありますか? $y \mathrel{R} x \iff x = y + 1$はどうでしょうか？
2. $\{0, 1, 2, 3\}$ 上の $0 \mathrel{R} 1$、$0 \mathrel{R} 2$、$1 \mathrel{R} 3$、$2 \mathrel{R} 3$ との関係の点の順位を与えてください。
3. $A$ を推移的な集合とする。各 $x \in A$ の $\operatorname{pred}_\in(x) = x$ を表示します。
:::
