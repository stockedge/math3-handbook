---
title: 「原始再帰」
---

F1 は、開始値と、前のもの (@prop:recursion-unique) から各値を与えるルールによってシーケンスを定義しました。プリミティブ再帰は、パラメーター $x$ が引き継がれ、クラスから取得された開始とルールを備えた定義です。

::: definition def:prec-primitive-recursion (原始再帰)
$k \ge 1$、$f \colon \mathbb{N}^k \to \mathbb{N}$、$g \colon \mathbb{N}^{k + 2} \to \mathbb{N}$とします。 $f$ および $g$ からの **原始帰納** によって定義された関数 $h = \operatorname{Rec}(f, g) \colon \mathbb{N}^{k + 1} \to \mathbb{N}$ は、次のように与えられます。
$$ h(x, 0) = f(x), \qquad h(x, y + 1) = g(x, y, h(x, y)). $$ {#eq:prec-schema}
数値 $a$ および $g \colon \mathbb{N}^2 \to \mathbb{N}$ の場合、関数 $h = \operatorname{Rec}(a, g) \colon \mathbb{N} \to \mathbb{N}$ は $h(0) = a$ および $h(y + 1) = g(y, h(y))$ によって与えられます。
:::

::: lean def:prec-primitive-recursion
:::

それぞれの固定 $x$ について、シーケンス $y \mapsto h(x, y)$ は開始値とルールによって定義されるため、@prop:recursion-unique は、最大 1 つの関数が @eq:prec-schema を満たすことを示します。 1 つの関数は、$h(x, 0)$ を計算し、次に $h(x, 1)$ というように $h(x, y)$ まで計算し、最後の値を $h(x, y)$ として取得します。このループがスキーマのアルゴリズムです。 @fig:prec-schema は、以下に定義されている乗算に対してそれを実行します。

::: figure fig:prec-schema {fig=f5-prec-schema width=1.0}
$h = \operatorname{mult}$ および $x = 3$ のループとしてのスキーマ @eq:prec-schema。開始 $f(x) = 0$ は $h(3, 0)$ を与え、各矢印はステップ $g(x, y, \cdot)$ を 1 回適用し、$x$ を追加します。 $y = 4$ 矢印の後、ループは $h(3, 4) = 12$ を保持します。矢印の数は最後の引数であり、ループが開始される前にわかります。
:::

::: definition def:prec-primitive-recursive (原始再帰関数)
**プリミティブ再帰関数**は、@def:prec-initial の初期関数を含む関数の最小クラスを形成し、@def:prec-primitive-recursion の両方の形式の合成およびプリミティブ再帰の下で閉じられます。
:::

::: lean def:prec-primitive-recursive
:::

「最小」とは、$\operatorname{zero}$、$\operatorname{succ}$、射影、合成、および $\operatorname{Rec}$ の 2 つの形式から構築された用語がそれを示すとき、関数はまさにプリミティブ帰納的であることを意味します。用語が示す関数のセットには初期関数が含まれており、ルールに従って閉じられており、これらのプロパティを持つすべてのクラスにそれが含まれています。すべての基本的な再帰関数がプロパティを持つことを証明するには、初期関数がプロパティを持ち、ルールがそれを保持することを示すだけで十分です。これは *用語の帰納* であり、この章のほとんどの証明でこれが使用されます。

## 算数

::: proposition prop:prec-arithmetic (算術演算は原始的な再帰的です)
関数 $x + y$、$x \cdot y$、$x^y$ と $x^0 = 1$、および $x!$ は基本的な帰納的です。以前の $\operatorname{pred}(x) = x \mathbin{\dot -} 1$ と切り捨てられた減算 $x \mathbin{\dot -} y$ も同様です。これは、$x \ge y$ の場合は $x - y$、そうでない場合は $0$ になります。記号 $\operatorname{sg}(x)$ ($x = 0$ の場合は $0$、それ以外の場合は $1$)、関数 $\overline{\operatorname{sg}}(x) = 1 \mathbin{\dot -} \operatorname{sg}(x)$、$|x - y|$、$\min(x, y)$、および $\max(x, y)$ も同様です。
:::

::: proof
すでに処理された関数に関するステップを使用して、それぞれに再帰を与えます。 @sec:prec-initial で合意されているように、引数を抽出する投影は暗黙的に残されます。

- $\operatorname{add}(x, 0) = x$と$\operatorname{add}(x, y + 1) = \operatorname{succ}(\operatorname{add}(x, y))$。用語としては、$\operatorname{add} = \operatorname{Rec}(\operatorname{proj}^1_1, \operatorname{succ} \circ \operatorname{proj}^3_3)$。
- $\operatorname{mult}(x, 0) = 0$ と $\operatorname{mult}(x, y + 1) = \operatorname{add}(\operatorname{mult}(x, y), x)$ なので、$\operatorname{mult} = \operatorname{Rec}(\operatorname{zero}, \operatorname{add} \circ (\operatorname{proj}^3_3, \operatorname{proj}^3_1))$。
- $\operatorname{pow}(x, 0) = 1$と$\operatorname{pow}(x, y + 1) = \operatorname{mult}(\operatorname{pow}(x, y), x)$。
- $0! = 1$ と $(y + 1)! = \operatorname{mult}(y + 1, y!)$ なので、$y \mapsto y! = \operatorname{Rec}(1, \operatorname{mult} \circ (\operatorname{succ} \circ \operatorname{proj}^2_1, \operatorname{proj}^2_2))$。
- $\operatorname{pred}(0) = 0$ と $\operatorname{pred}(y + 1) = y$ なので、$\operatorname{pred} = \operatorname{Rec}(0, \operatorname{proj}^2_1)$。
- $x \mathbin{\dot -} 0 = x$と$x \mathbin{\dot -} (y + 1) = \operatorname{pred}(x \mathbin{\dot -} y)$。
- $\operatorname{sg}(0) = 0$ および $\operatorname{sg}(y + 1) = 1$。ステップが定数 $1$ である再帰。すると$\overline{\operatorname{sg}}(x) = 1 \mathbin{\dot -} \operatorname{sg}(x)$が合成になります。
- $|x - y| = (x \mathbin{\dot -} y) + (y \mathbin{\dot -} x)$、$\min(x, y) = x \mathbin{\dot -} (x \mathbin{\dot -} y)$、$\max(x, y) = x + (y \mathbin{\dot -} x)$ はコンポジションです。

各方程式は、左側の関数の定義 (たとえば、$x \mathbin{\dot -} (y + 1) = (x \mathbin{\dot -} y) \mathbin{\dot -} 1$) によって成立します。 @prop:recursion-unique により、再帰によってその関数が定義されます。
:::

::: lean prop:prec-arithmetic
:::

項はツリーであり、@fig:prec-tree は $\operatorname{mult}$ の項を描画します。その内部ノードはルールであり、そのリーフは初期関数です。同じ関数には別の項があります。たとえば、$\operatorname{mult} \circ (\operatorname{proj}^2_2, \operatorname{proj}^2_1)$ は交換法則により $x \cdot y$ も表しますが、別の方法で計算されます。

::: figure fig:prec-tree {fig=f5-prec-tree width=1.0}
ツリーとしての $\operatorname{mult} = \operatorname{Rec}(\operatorname{zero}, \operatorname{add} \circ (\operatorname{proj}^3_3, \operatorname{proj}^3_1))$ という用語。各ルール ノードのアリティが括弧内に示されています。サブツリー $\operatorname{add} = \operatorname{Rec}(\operatorname{proj}^1_1, \operatorname{succ} \circ \operatorname{proj}^3_3)$ には $5$ ノードがあり、ツリー全体には $10$ があります。構成ノードには、最初に $g$ がリストされ、次に $f_1, \dots, f_l$ がリストされます。
:::

## 評価

用語はプログラムであり、その評価はツリー上の帰納的なウォークです。

::: algorithm alg:prec-eval (用語を評価する)
入力: アリティ $k$ および $x \in \mathbb{N}^k$ の整形式項 $t$。出力: 値 $t(x)$。

1. $t = \operatorname{zero}$ の場合、$0$ を返します。 $t = \operatorname{succ}$ の場合、$x_1 + 1$ を返します。 $t = \operatorname{proj}^k_i$の場合、$x_i$を返します
2. $t = g \circ (f_1, \dots, f_l)$の場合: $j = 1, \dots, l$の場合は$y_j \leftarrow \operatorname{Eval}(f_j, x)$にします。 $\operatorname{Eval}(g, y_1, \dots, y_l)$を返す
3. $t = \operatorname{Rec}(f, g)$ と $x = (x', y)$ の場合: $v \leftarrow \operatorname{Eval}(f, x')$ にします。 $i = 0, 1, \dots, y - 1$ の場合は $v \leftarrow \operatorname{Eval}(g, x', i, v)$ にします。 $v$を返す
4. $t = \operatorname{Rec}(a, g)$ と $x = (y)$ の場合: $v \leftarrow a$ にします。 $i = 0, 1, \dots, y - 1$ の場合は $v \leftarrow \operatorname{Eval}(g, i, v)$ にします。 $v$を返す
:::

パッケージのメソッド `Eval` がこれを実行します。訪問するノードごとに 1 つずつ独自の呼び出しをカウントするため、期間のコストを測定できます。

```go file=examples/F5/prec/prec.go region=eval
// Eval returns t(x) and adds to *calls the number of applications of
// initial functions and of rules that the evaluation makes, one for each
// call of eval. The recursion runs as a loop that counts y up from 0.
func (t *Term) Eval(calls *int, x ...int) int {
    *calls++
    switch t.Kind {
    case KZero:
        return 0
    case KSucc:
        return x[0] + 1
    case KProj:
        return x[t.I-1]
    case KComp:
        ys := make([]int, len(t.Sub)-1)
        for j, f := range t.Sub[1:] {
            ys[j] = f.Eval(calls, x...)
        }
        return t.Sub[0].Eval(calls, ys...)
    case KRec:
        k := len(x) - 1
        h := t.Sub[0].Eval(calls, x[:k]...)
        for y := 0; y < x[k]; y++ {
            h = t.Sub[1].Eval(calls, append(append([]int{}, x[:k]...), y, h)...)
        }
        return h
    default: // KRec0
        h := t.A
        for y := 0; y < x[0]; y++ {
            h = t.Sub[0].Eval(calls, y, h)
        }
        return h
    }
}
```

$\operatorname{add}(x, y)$ では、ウォークは $3y + 2$ 呼び出しを行います。ルートに 1 つ、$\operatorname{proj}^1_1$ に 1 つ、ループの各パスに 3 つ、コンポジション、プロジェクション、およびサクセサーに呼び出します。 $\operatorname{mult}(x, y)$ では、$i$ を渡すには 3 回の呼び出しと、最後の引数 $x$ との加算が必要なため、$2 + y(3x + 5)$ 呼び出しが行われます。したがって、$\operatorname{mult}(3, 4)$ は $58$ コールを受け取り、$\operatorname{mult}(2, 3)$ は $35$ を受け取ります。階乗 $4! = 24$ は $178$ 呼び出しを受け取ります。このセクションの用語は、レジスタ プログラムと同様に単位を数えることによって計算され、コストは値とともに増加します。

::: theorem thm:prec-computable (Primitive recursive functions are computable) {lean="none: the proof needs register programs for the basic functions and the rules, which this library has not stated yet"}
すべての基本的な再帰関数は合計されており、レジスタ プログラムによって計算可能です。
:::

::: proof
用語の帰納法によって。初期関数は合計であり、それぞれは短いレジスタ プログラムによって計算されます。 $\operatorname{zero}$ のプログラムはすぐに停止し、$\operatorname{succ}$ のプログラムは $R_1$ を $R_0$ に移動して $1$ を追加し、$\operatorname{proj}^k_i$ のプログラムは $R_i$ を $R_0$ に移動します。

計算可能な関数の合計の構成 $g \circ (f_1, \dots, f_l)$ が合計であり、@prop:rgm-macro で計算可能です。

$h = \operatorname{Rec}(f, g)$ と $f$ および $g$ を合計し、プログラム $F$ および $G$ によって計算されます。関数 $h$ は合計です。各 $x$ について、$y$ の帰納により、$h(x, y)$ が定義されていることを示します。 3 つの新しいレジスタ $c$、$d$、および $e$ を取り上げます。マクロ プログラムは、最初に $R_c \leftarrow F(R_1, \dots, R_k)$、$R_d \leftarrow 0$、および $R_e \leftarrow R_{k + 1}$ を設定します。次にループを実行します。$R_e = 0$ の場合はループを終了します。それ以外の場合は、$R_e$ から $1$ を減算し、$R_c \leftarrow G(R_1, \dots, R_k, R_d, R_c)$ を設定し、$1$ を $R_d$ に加算して、戻ります。ループの後、$R_0 \leftarrow R_c$ を設定して停止します。テストと減算は $\mathrm{dec}(e, \cdot)$ の 1 つの命令です。パス上の帰納法により、パス $i$ の後、レジスタ $R_c$ は $h(x, i)$ を保持し、$R_d$ は $i$ を保持し、ループは $y$ パスを作成します。したがって、プログラムは $R_0$ の $h(x, y)$ で停止し、@prop:rgm-macro でレジスタ プログラムに変わります。 $\operatorname{Rec}(a, g)$の形状は当初の$R_c \leftarrow a$と同じです。
:::

再帰のループのパス数は開始時にわかっているため、すべての基本的な再帰関数は合計になります。これは、第 1 章のレジスタ プログラムにはない特性です。$\mathrm{dec}$ によるループとジャンプは永久に実行される可能性があります。

::: check chk:prec-recursion
1. $\operatorname{mult}$ の用語のスタイルで、用語として $\operatorname{pow}$ を記述します。
2. $h = \operatorname{Rec}(\operatorname{proj}^1_1, \operatorname{mult} \circ (\operatorname{proj}^3_3, \operatorname{proj}^3_3))$ にしましょう。 $h(2, 0)$、$h(2, 1)$、$h(2, 2)$、$h(2, 3)$ を計算し、$h(x, y)$ の式を求めます。
3. @alg:prec-eval は $\operatorname{add}(5, 4)$ および $\operatorname{add}(4, 5)$ で何回呼び出しますか?
:::
