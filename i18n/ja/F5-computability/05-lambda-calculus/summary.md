---
title: 概要
---

- λ 項は α 相当まで取り込まれ、置換によりキャプチャが回避されます (@def:lcalc-term、@prop:lcalc-substitution)。
- ステップは redex $(\lambda x.\, M) N$ を $M[N/x]$ に契約します。 β 正規形には redex がなく、$\Omega$ には正規形がありません (@def:lcalc-beta、@def:lcalc-normal-form、@alg:lcalc-reduce)。
- β還元はコンフルエント(@thm:lcalc-church-rosser)であるため、正規形は一意であり、正規順序によってそれらが見つかります(@thm:lcalc-unique-normal-form、@thm:lcalc-standardization)。
- 教会数字は算術を伝え、前任者はペア (@prop:lcalc-arithmetic、@prop:lcalc-predecessor) で反復されます。
- 再帰は固定小数点、$\mathsf{Y} F$ または $\Theta F$ (@thm:lcalc-fixed-point、@prop:lcalc-y-combinator) です。
- λ で定義可能な関数は、部分再帰関数 (@thm:lcalc-equivalence) です。
- 括弧の抽象化により、すべての λ 項が $\mathsf{S}$ および $\mathsf{K}$ (@thm:lcalc-bracket) に変換されます。

|記号 |意味 |セクション |
| --- | --- | --- |
| $M \mathrel{=_\alpha} N$ | α-等価性、束縛された変数の名前までの等価性 | @sec:lcalc-terms |
| $M \to_\beta N$ | β還元の一歩 | @sec:lcalc-beta |
| $M \twoheadrightarrow_\beta N$ |ゼロ以上のステップでの β 還元 | @sec:lcalc-beta |
| $M \mathrel{=_\beta} N$ | β 変換、β 還元を含む最小等価関係 | @sec:lcalc-beta |
| $\Omega$ | $(\lambda x.\, x x)(\lambda x.\, x x)$ という用語は、それ自体にのみ帰着します。 |
| $M \Rightarrow N$ | λ 項の並列縮約、一度に縮約された任意の Redex のセット | @sec:lcalc-church-rosser |
| $c_n$ |教会数字 $n$、用語 $\lambda f x.\, f^n x$ | |
| $\mathsf{Y}$ |カリーの固定小数点コンビネーター $\lambda f.\, (\lambda x.\, f (x x))(\lambda x.\, f (x x))$ | |
| $\Theta$ |チューリングの固定小数点コンビネータ $A A$ と $A = \lambda x f.\, f (x x f)$ | |
| $\mathsf{S}$ |コンビネータ $\lambda x y z.\, x z (y z)$ | |
| $\mathsf{K}$ |コンビネータ $\lambda x y.\, x$ | |
