---
title: 「部分再帰関数」
---

第 3 章のルールは、結果がどこで定義されるかを述べた後は、そのままの部分関数に適用されます。 @def:rgm-partial-function の $\simeq$ という表記で、合成と原始帰納を読み取ります。
$$ h(x) \simeq g(f_1(x), \dots, f_l(x)), \qquad h(x, 0) \simeq f(x), \quad h(x, y + 1) \simeq g(x, y, h(x, y)). $$ {#eq:murec-rules}

::: proposition prop:murec-composition-partial (ルールのドメイン)
$f$、$g$、$f_1, \dots, f_l$ を正しい数の引数の部分関数とします。

1. コンポジット $h = g \circ (f_1, \dots, f_l)$ は、すべての $f_i(x)$ が定義され、$g$ が $(f_1(x), \dots, f_l(x))$ で定義されるときに、$x$ で定義されます。
2. 再帰 $h = \operatorname{Rec}(f, g)$ は、$f(x)$ が定義され、$z < y$ ごとに $g(x, z, h(x, z))$ が定義されるとき、ちょうど $(x, y)$ で定義されます。次に、$h(x, z)$ がすべての $z \le y$ に対して定義されます。$h(x, \cdot)$ のドメインは、$\mathbb{N}$ の初期セグメントです。
3. すべての $z < y$ に対して $f(x, y) = 0$ および $f(x, z)$ が定義された $y$ がある場合、最小化 $h(x) = \mu y \, [\, f(x, y) = 0 \,]$ は $x$ で定義されます。
:::

::: proof
パート 1 は、コンポジットの $\simeq$ の意味です。パート 2 では、$y$ の誘導: $f(x)$ の場合は $h(x, 0) \simeq f(x)$ が定義され、$h(x, y)$ の場合は $h(x, y + 1)$ が定義され、$(x, y, h(x, y))$ で $g$ が定義されます。その3は@def:murec-minimizationです。
:::

::: lean prop:murec-composition-partial
:::

パート 1 では、$g$ がその引数を使用していない場合でも、一部の $f_i(x)$ が未定義の場合、コンポジットは未定義です。つまり、$f$ が存在する場所の $\operatorname{zero}(f(x))$ は未定義です。これはプログラムが従う規則です。 @prop:rgm-macro のマクロと同様に、$g$ を呼び出す前にすべての引数を計算します。

::: definition def:murec-partial-recursive (部分再帰関数)
**部分再帰関数**は、@def:prec-initial の初期関数 $\operatorname{zero}$、$\operatorname{succ}$、および $\operatorname{proj}^k_i$ を含む最小クラスの部分関数 $\mathbb{N}^k \rightharpoonup \mathbb{N}$ ($k \ge 1$ の場合) であり、合成、原始帰納、および最小化の下で閉じられます。ドメインは@prop:murec-composition-partialのものです。
:::

::: lean def:murec-partial-recursive
:::

第 3 章と同様、関数は、何らかの用語がそれを示している場合にのみ部分帰納的になります。この条件は、$\mu y \, [\, f(x, y) = 0 \,]$ に対するもう 1 つのルール $\operatorname{Mu}(f)$ を含む第 3 章のものであり、$f$ には $k + 1 \ge 2$ 引数があります。第 3 章の定数再帰 $\operatorname{Rec}(a, g)$ は必要ありません。$\operatorname{zero}$ と射影は少なくとも 1 つの引数を取るため、パッケージ `mu` の $\operatorname{pred}$ の用語のように、1 つの引数での再帰はダミーの最初の引数を運ぶことができます。

::: definition def:murec-total-recursive (合計再帰関数)
**合計再帰関数**は、合計である部分再帰関数です。述語は、その指標関数が完全に帰納的である場合、*帰納的*になります。
:::

::: lean def:murec-total-recursive
:::

多くの本では、完全な再帰関数については *再帰関数*、再帰標識関数を含むセットについては *再帰集合* と書かれています。第 3 章のルールがここに含まれるため、すべての基本的な再帰関数は完全に帰納的です。 Ackermann-Péter 関数は、@sec:murec-minimization の最後での検索による完全な帰納的であり、原始的な帰納的ではありません。したがって、再帰関数の合計はさらに大きなクラスになります。

## 例

::: proposition prop:murec-inverse (増加関数の逆関数)
$f \colon \mathbb{N} \to \mathbb{N}$ が完全に帰納的で厳密に増加するとします。

1. 部分関数 $f^{-1}(y) = \mu x \, [\, f(x) = y \,]$ は部分帰納的です。これは、$f$ の範囲で正確に定義されており、そこから $f(f^{-1}(y)) = y$ になります。
2. $f$ の範囲は再帰セットです。 $f$ がプリミティブ再帰の場合、範囲はプリミティブ再帰セットになります。
:::

::: proof
1. 関数 $(y, x) \mapsto |f(x) - y|$ は完全帰納的であり、$f^{-1}$ はその最小化です。厳密に増加する $f$ は 1 対 1 であるため、$f^{-1}(y)$ は、$f(x) = y$ が存在する場合は $f(x) = y$ を持つ一意の $x$ であり、それ以外の場合は未定義です。
2. 厳密に増加する $f$ は、$x$ の帰納法により、$f(x) \ge x$ を満たします。したがって、$x = y$ の $f(x) \ge y$ と、$g(y) = \mu x \, [\, f(x) \ge y \,]$ の検索は $x \le y$ で停止します。次に、$x < g(y)$ の場合は $f(x) < y$、$x > g(y)$ の場合は $f(x) > f(g(y))$ であるため、$y$ は、$f(g(y)) = y$ のとき、ちょうど $f$ の範囲内になります。検索は $y$ によって制限されるため、プリミティブ帰納的 $f$ の場合、これは @def:prec-bounded-minimization の有界最小化となり、テストはプリミティブ帰納的になります。
:::

::: lean prop:murec-inverse
:::

$f(x) = x^2$ の場合、これにより平方根の正確な平方根が得られます。 @prop:prec-nth-prime の $n$ 番目の素数である $f(n) = p_n$ の場合、素数に定義された素数のインデックス $\mu n \, [\, p_n = y \,]$ が得られます。

次の例は、まだ誰も手動で計算できない部分再帰関数を示しています。ゴールドバッハの予想によれば、すべての偶数 $2n \ge 4$ は 2 つの素数の合計です。しましょう
$$ \gamma(x) = \mu n \, [\, n \ge 2 \text{ and } 2n \text{ is not the sum of two primes} \,]. $$ {#eq:ムレック-ゴールドバッハ}
括弧内の述語は基本的な帰納的であり、量化子は $2n$ で区切られます。したがって、$\gamma$ は部分帰納的です。これは $x$ には依存しません。つまり、値が $n$ である定数関数 ($2n$ が最も反例が少ない)、または推測が主張するように空の関数です。どちらも部分帰納的であり、$\gamma$ がどちらであるかは誰も知りません。検索による定義により、関数が部分帰納的であることがわかります。ドメインは教えてくれません。

## 予算による評価

評価は永久に実行される可能性があるため、@alg:prec-eval の再帰だけでは $\mu$ を含む項を評価できません。パッケージの評価者は通話の予算を持ちます。予算がなくなると、「これまでのところ未定義」と報告されます。値が未定義であるか、より大きな予算が必要な可能性がありますが、予算によって 2 つが区別されることはありません。

::: algorithm alg:murec-eval (予算を使用して部分再帰項を評価する)
入力: $k$ 引数の項 $t$、$x \in \mathbb{N}^k$ および予算 $b$。出力: $t(x)$、または「これまでのところ未定義」。

1. $b = 0$ の場合、「これまでのところ未定義」を報告します。それ以外の場合は、$b$ から $1$ を取得します。
2. 初期関数、合成、または再帰の場合は、@alg:prec-eval として実行し、パーツがそれを報告するとすぐに「これまでのところ未定義」を渡します
3. $\operatorname{Mu}(f)$ の場合: $y = 0, 1, 2, \dots$ の場合、$b$ の残りで $f(x, y)$ を評価します。 「これまでのところ未定義」を渡し、値 $0$ を持つ最初の $y$ を返します。
:::

```go file=examples/F5/mu/mu.go region=eval
// Eval returns t(x) when the evaluation needs at most *budget calls, one
// for each application of an initial function or a rule, and takes the calls
// from *budget. It returns ok = false, "undefined so far", when the budget
// runs out; the value is then undefined or needs a larger budget.
func (t *Term) Eval(budget *int, x ...int) (v int, ok bool) {
    if *budget == 0 {
        return 0, false
    }
    *budget--
    switch t.Kind {
    case KZero:
        return 0, true
    case KSucc:
        return x[0] + 1, true
    case KProj:
        return x[t.I-1], true
    case KComp:
        ys := make([]int, len(t.Sub)-1)
        for j, f := range t.Sub[1:] {
            if ys[j], ok = f.Eval(budget, x...); !ok {
                return 0, false
            }
        }
        return t.Sub[0].Eval(budget, ys...)
    case KRec:
        k := len(x) - 1
        h, ok := t.Sub[0].Eval(budget, x[:k]...)
        for y := 0; ok && y < x[k]; y++ {
            h, ok = t.Sub[1].Eval(budget, append(append([]int{}, x[:k]...), y, h)...)
        }
        return h, ok
    default: // KMu: try y = 0, 1, 2, ... in turn
        for y := 0; ; y++ {
            v, ok := t.Sub[0].Eval(budget, append(append([]int{}, x...), y)...)
            if !ok {
                return 0, false
            }
            if v == 0 {
                return y, true
            }
        }
    }
}
```

各呼び出しはバジェットの 1 単位を使用するため、ステップ 3 のループは終了します。$f(x, y)$ が $0$ になるか、バジェットがなくなるかのいずれかです。 $t(x)$ が定義されている場合、ある程度の予算、つまり評価で行われる呼び出しの数が十分に大きくなります。 $t(x)$ が未定義の場合、すべての予算が不足します。したがって、エバリュエーターが値を返す $(x, b)$ のセットは決定可能であり、$t(x)$ は、その中に何らかの $b$ が含まれている場合に正確に定義されます。第 8 章では、「何らかの検索が成功したときに定義される」この形状を集合のクラスにします。

@fig:murec-search の整数平方根、加算、乗算、および $\mathbin{\dot -}$ から構築された $\operatorname{Mu}(\operatorname{sq})$ と $\operatorname{sq}(x, y) = (x + 1) \mathbin{\dot -} (y + 1)^2$ は、$604$ 呼び出しのバジェットで $x = 10$ で $3$ を与え、$603$ で「これまでに未定義」を報告します。 $\mu y \, [\, x + 1 = 0 \,]$ の $\operatorname{Mu}(\operatorname{succ} \circ \operatorname{proj}^2_1)$ という用語は、すべての予算について「これまでのところ未定義」であることを報告します。

::: check chk:murec-partial
1. $f$ はどこでも未定義にします。 $\operatorname{proj}^2_1(x, f(x))$ と $\operatorname{Rec}(\operatorname{proj}^1_1, f')(x, y)$ はどこで定義されますか? $f'(x, z, w) \simeq f(w)$ はどこで定義されますか?
2. @prop:murec-inverse を使用して、$50$ が $x \mapsto x^2 + 1$ の値であるかどうかを判断します。
3. なぜ予算では「未定義」と「さらにコールが必要」を区別できないのでしょうか?
:::
